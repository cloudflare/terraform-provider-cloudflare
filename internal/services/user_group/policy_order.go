// This file is not generated. It is maintained by hand.

package user_group

import (
	"slices"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
)

// The IAM API returns a user group's policies, and each policy's permission
// groups and resource groups, in its own order (internal ID order), not in the
// order they were sent. These attributes are lists, so a config in any other
// order planned an in-place update on every run (GitHub #7097).
//
// unmarshalPoliciesCustom decodes the Read response, then puts the policies
// and their groups back in the order of the prior state. A policy matches a
// prior policy when it has the same access and the same permission and
// resource group IDs. Policies and groups the prior state doesn't have go
// last, in the API's order, so a change made outside Terraform still shows.
//
// Create and Update don't need this: they decode with UnmarshalComputed, which
// leaves the planned policies alone.

// unmarshalPoliciesCustom unmarshals a Read response into env, then reorders
// its policies to match the policies already in env.Result (the prior state).
func unmarshalPoliciesCustom(data []byte, env *UserGroupResultEnvelope) error {
	prior := snapshotPolicies(env.Result.Policies)
	if err := apijson.Unmarshal(data, env); err != nil {
		return err
	}
	reorderPolicies(env.Result.Policies, prior)
	return nil
}

// policySnapshot is a prior policy's identity and group order, copied out of
// the model before the response is decoded over it.
type policySnapshot struct {
	key              string
	permissionGroups []string
	resourceGroups   []string
}

func snapshotPolicies(policies *[]*UserGroupPoliciesModel) []policySnapshot {
	if policies == nil {
		return nil
	}
	snaps := make([]policySnapshot, 0, len(*policies))
	for _, p := range *policies {
		pgs, rgs := policyGroupIDs(p)
		snaps = append(snaps, policySnapshot{
			key:              policyKey(p, pgs, rgs),
			permissionGroups: pgs,
			resourceGroups:   rgs,
		})
	}
	return snaps
}

func policyGroupIDs(p *UserGroupPoliciesModel) (permissionGroups, resourceGroups []string) {
	if p == nil {
		return nil, nil
	}
	if p.PermissionGroups != nil {
		for _, g := range *p.PermissionGroups {
			permissionGroups = append(permissionGroups, permissionGroupID(g))
		}
	}
	if p.ResourceGroups != nil {
		for _, g := range *p.ResourceGroups {
			resourceGroups = append(resourceGroups, resourceGroupID(g))
		}
	}
	return permissionGroups, resourceGroups
}

// policyKey identifies a policy by its access and its group IDs, ignoring the
// order of the groups. Access is compared case-insensitively, as the schema
// validates it.
func policyKey(p *UserGroupPoliciesModel, permissionGroups, resourceGroups []string) string {
	access := ""
	if p != nil {
		access = strings.ToLower(p.Access.ValueString())
	}
	pgs := slices.Clone(permissionGroups)
	rgs := slices.Clone(resourceGroups)
	slices.Sort(pgs)
	slices.Sort(rgs)
	return access + "\x00" + strings.Join(pgs, "\x01") + "\x00" + strings.Join(rgs, "\x01")
}

func permissionGroupID(g *UserGroupPoliciesPermissionGroupsModel) string {
	if g == nil {
		return ""
	}
	return g.ID.ValueString()
}

func resourceGroupID(g *UserGroupPoliciesResourceGroupsModel) string {
	if g == nil {
		return ""
	}
	return g.ID.ValueString()
}

// reorderPolicies puts the policies in the prior order, and the groups of each
// matched policy in that policy's prior order. Unmatched policies keep the
// API's order after the matched ones.
func reorderPolicies(policies *[]*UserGroupPoliciesModel, prior []policySnapshot) {
	if policies == nil || len(*policies) == 0 || len(prior) == 0 {
		return
	}
	current := *policies
	// key -> indexes of the current policies with that key, in API order.
	byKey := make(map[string][]int, len(current))
	for i, p := range current {
		pgs, rgs := policyGroupIDs(p)
		key := policyKey(p, pgs, rgs)
		byKey[key] = append(byKey[key], i)
	}
	used := make([]bool, len(current))
	ordered := make([]*UserGroupPoliciesModel, 0, len(current))
	for _, snap := range prior {
		candidates := byKey[snap.key]
		if len(candidates) == 0 {
			continue
		}
		i := candidates[0]
		byKey[snap.key] = candidates[1:]
		used[i] = true
		if p := current[i]; p != nil {
			reorderByID(p.PermissionGroups, snap.permissionGroups, permissionGroupID)
			reorderByID(p.ResourceGroups, snap.resourceGroups, resourceGroupID)
		}
		ordered = append(ordered, current[i])
	}
	for i, p := range current {
		if !used[i] {
			ordered = append(ordered, p)
		}
	}
	*policies = ordered
}

// reorderByID sorts items into the order of priorIDs. Items whose ID isn't in
// priorIDs go last, in their current order.
func reorderByID[T any](items *[]T, priorIDs []string, id func(T) string) {
	if items == nil || len(*items) == 0 {
		return
	}
	position := make(map[string]int, len(priorIDs))
	for i, v := range priorIDs {
		if _, ok := position[v]; !ok {
			position[v] = i
		}
	}
	slices.SortStableFunc(*items, func(a, b T) int {
		posA, okA := position[id(a)]
		posB, okB := position[id(b)]
		switch {
		case okA && okB:
			return posA - posB
		case okA:
			return -1
		case okB:
			return 1
		default:
			return 0
		}
	})
}
