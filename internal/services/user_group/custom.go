package user_group

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// These are the writable projections of the API objects. Response-only fields
// such as timestamps and scope metadata are never recorded or sent back.
type groupRef struct {
	ID string `json:"id"`
}

type scopeObject struct {
	Key string `json:"key"`
}

type groupScope struct {
	Key     string        `json:"key"`
	Objects []scopeObject `json:"objects"`
}

type policyResourceGroup struct {
	ID    string      `json:"id,omitempty"`
	Scope *groupScope `json:"scope,omitempty"`
}

type userGroupPolicy struct {
	Access           string                `json:"access"`
	PermissionGroups []groupRef            `json:"permission_groups"`
	ResourceGroups   []policyResourceGroup `json:"resource_groups"`
}

func parseResourceGroups(value string) ([]policyResourceGroup, error) {
	// Decode the array separately so trailing JSON is rejected while unknown
	// fields within groups are rejected by the strict decoder below.
	var entries []json.RawMessage
	if err := json.Unmarshal([]byte(value), &entries); err != nil {
		return nil, fmt.Errorf("expected a JSON array: %w", err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("expected a non-empty JSON array")
	}
	groups := make([]policyResourceGroup, len(entries))
	for i, entry := range entries {
		decoder := json.NewDecoder(bytes.NewReader(entry))
		decoder.DisallowUnknownFields()
		g := &groups[i]
		if err := decoder.Decode(g); err != nil {
			return nil, fmt.Errorf("resource group %d: %w", i, err)
		}
		if g.ID != "" {
			if g.Scope != nil {
				return nil, fmt.Errorf("resource group %d: an ID cannot be combined with an inline definition", i)
			}
			continue
		}
		if g.Scope == nil || g.Scope.Key == "" || len(g.Scope.Objects) == 0 {
			return nil, fmt.Errorf("resource group %d: specify an ID or a scope with a key and at least one object", i)
		}
		for _, o := range g.Scope.Objects {
			if o.Key == "" {
				return nil, fmt.Errorf("resource group %d: scope object keys must not be empty", i)
			}
		}
	}
	return groups, nil
}

type resourceGroupsValidator struct{}

func (resourceGroupsValidator) Description(context.Context) string {
	return "Must be a non-empty JSON array of resource group references or inline definitions."
}

func (v resourceGroupsValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (resourceGroupsValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := parseResourceGroups(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid resource groups JSON", err.Error())
	}
}

func policyForWrite(p *UserGroupPoliciesModel) (userGroupPolicy, error) {
	var out userGroupPolicy
	if p == nil {
		return out, fmt.Errorf("policy cannot be null")
	}
	out.Access = p.Access.ValueString()
	if p.PermissionGroups != nil {
		out.PermissionGroups = make([]groupRef, 0, len(*p.PermissionGroups))
		for _, pg := range *p.PermissionGroups {
			if pg == nil || pg.ID.ValueString() == "" {
				return out, fmt.Errorf("permission group ID must not be empty")
			}
			out.PermissionGroups = append(out.PermissionGroups, groupRef{ID: pg.ID.ValueString()})
		}
	}
	var err error
	out.ResourceGroups, err = parseResourceGroups(p.ResourceGroups.ValueString())
	return out, err
}

func (m UserGroupModel) marshalWithPolicies(clearPolicies bool) ([]byte, error) {
	data, err := apijson.MarshalRoot(m)
	if err != nil || (m.Policies == nil && !clearPolicies) {
		return data, err
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, err
	}
	var policies []userGroupPolicy
	if m.Policies != nil {
		policies = make([]userGroupPolicy, 0, len(*m.Policies))
		for i, policy := range *m.Policies {
			p, err := policyForWrite(policy)
			if err != nil {
				return nil, fmt.Errorf("policies[%d]: %w", i, err)
			}
			policies = append(policies, p)
		}
	}
	body["policies"], err = json.Marshal(policies)
	if err != nil {
		return nil, err
	}
	return json.Marshal(body)
}

// fingerprint compares complete policies, including resource scope, so two
// policies with the same permission groups never match by position alone.
// It sorts copies so the original Terraform order and JSON text stay intact.
func (p userGroupPolicy) fingerprint() string {
	p.Access = strings.ToLower(p.Access)
	p.PermissionGroups = slices.Clone(p.PermissionGroups)
	sort.Slice(p.PermissionGroups, func(i, j int) bool { return p.PermissionGroups[i].ID < p.PermissionGroups[j].ID })
	groups := make([]string, len(p.ResourceGroups))
	for i, g := range p.ResourceGroups {
		if g.Scope != nil {
			scope := *g.Scope
			scope.Objects = slices.Clone(scope.Objects)
			sort.Slice(scope.Objects, func(i, j int) bool { return scope.Objects[i].Key < scope.Objects[j].Key })
			g.Scope = &scope
		}
		groups[i] = policyJSON(g)
	}
	sort.Strings(groups)
	return policyJSON(struct {
		Access string
		PGs    []groupRef
		Groups []string
	}{p.Access, p.PermissionGroups, groups})
}

func policyJSON(v any) string {
	// Only the concrete wire types above (strings, structs, and slices) are
	// passed here, so marshaling cannot fail.
	b, _ := json.Marshal(v)
	return string(b)
}

func unmarshalWithPolicies(data []byte, env *UserGroupResultEnvelope) error {
	var wire struct {
		Result struct {
			Policies []userGroupPolicy `json:"policies"`
		} `json:"result"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	prior := env.Result.Policies
	if err := apijson.Unmarshal(data, env); err != nil {
		return err
	}
	remote := wire.Result.Policies
	if remote == nil {
		// Gauss omits policies when empty. Keep an explicitly empty state list.
		if prior != nil && len(*prior) == 0 {
			env.Result.Policies = prior
		} else {
			env.Result.Policies = nil
		}
		return nil
	}

	available := make(map[string][]userGroupPolicy, len(remote))
	for i, p := range remote {
		for j, g := range p.ResourceGroups {
			if g.ID != "" {
				// Referenced groups include scope and metadata in responses; an ID
				// is the entire writable reference.
				p.ResourceGroups[j] = policyResourceGroup{ID: g.ID}
			} else if g.Scope == nil || g.Scope.Key == "" || len(g.Scope.Objects) == 0 {
				return fmt.Errorf("policies[%d].resource_groups[%d]: API returned neither a resource group ID nor a complete inline scope", i, j)
			}
		}
		k := p.fingerprint()
		available[k] = append(available[k], p)
	}
	matched := make([]*UserGroupPoliciesModel, 0, len(remote))
	if prior != nil {
		for _, model := range *prior {
			p, err := policyForWrite(model)
			if err != nil {
				continue
			}
			k := p.fingerprint()
			if candidates := available[k]; len(candidates) > 0 {
				matched = append(matched, model)
				available[k] = candidates[1:]
			}
		}
	}
	// Import and genuine drift have no exact prior match. Give them a stable
	// order without inventing a match between different scopes.
	keys := make([]string, 0, len(available))
	for k := range available {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, p := range available[k] {
			matched = append(matched, p.stateModel())
		}
	}
	env.Result.Policies = &matched
	return nil
}

func (p userGroupPolicy) stateModel() *UserGroupPoliciesModel {
	pgs := make([]*UserGroupPoliciesPermissionGroupsModel, 0, len(p.PermissionGroups))
	sort.Slice(p.PermissionGroups, func(i, j int) bool { return p.PermissionGroups[i].ID < p.PermissionGroups[j].ID })
	for _, pg := range p.PermissionGroups {
		pgs = append(pgs, &UserGroupPoliciesPermissionGroupsModel{ID: types.StringValue(pg.ID)})
	}
	for _, g := range p.ResourceGroups {
		if g.Scope != nil {
			sort.Slice(g.Scope.Objects, func(i, j int) bool { return g.Scope.Objects[i].Key < g.Scope.Objects[j].Key })
		}
	}
	sort.Slice(p.ResourceGroups, func(i, j int) bool { return policyJSON(p.ResourceGroups[i]) < policyJSON(p.ResourceGroups[j]) })
	return &UserGroupPoliciesModel{
		Access:           types.StringValue(strings.ToLower(p.Access)),
		PermissionGroups: &pgs,
		ResourceGroups:   types.StringValue(policyJSON(p.ResourceGroups)),
	}
}
