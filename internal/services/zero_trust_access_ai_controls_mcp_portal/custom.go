package zero_trust_access_ai_controls_mcp_portal

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// servers is modeled as a ListNestedAttribute rather than a set. A set made
// plan time O(N^2) in the number of updated_tools, because the framework
// addresses set elements by their whole value and rebuilds the entire server
// object (including every tool) for each nested attribute it visits. Set
// semantics also matched config and state elements by whole-object equality,
// which carried a stale on_behalf onto the wrong server (GitHub #7294).
//
// This is intentionally custom code. The upstream spec still marks servers
// with x-stainless-collection-type: set, so codegen emits SetNestedAttribute
// in schema.go and model.go. Keep the list override when resolving custom
// code conflicts in this package; do not take the generated set.
//
// The API does not return servers in the order they were written, so a list
// needs help to avoid perpetual diffs and "inconsistent result after apply"
// errors. Before the response is decoded, the servers array (and each server's
// updated_tools / updated_prompts) is reordered to match the prior plan or
// state, keyed on server_id (servers) and name (tools, prompts). Reordering
// the raw JSON, rather than the decoded model, matters because apijson merges
// list elements positionally: no_refresh fields such as a tool's alias and
// description are carried over from prior state by index, so the response must
// already be in prior order when it is decoded.
//
// When there is no prior order (import, or servers not configured), servers are
// sorted by server_id and tools/prompts keep the API order.
//
// Reordering alone is not enough when the response has a different set of
// elements than prior state (a server or tool was added or removed outside
// Terraform): positional merging would still copy a no_refresh value onto a
// neighbouring element. alignPriorServers therefore rebuilds the prior model so
// that each position holds the prior element with the same key as the
// response, or an empty element when there is none.

// serverOrderSnapshot captures the prior ordering of servers and of each
// server's nested tool and prompt overrides.
type serverOrderSnapshot struct {
	servers []string
	tools   map[string][]string
	prompts map[string][]string
}

// snapshotServerOrder extracts the current server ordering from a model. It
// returns nil when servers is null, unknown, or empty.
func snapshotServerOrder(m *ZeroTrustAccessAIControlsMcpPortalModel) *serverOrderSnapshot {
	if m == nil || m.Servers.IsNull() || m.Servers.IsUnknown() {
		return nil
	}
	elems := m.Servers.Elements()
	if len(elems) == 0 {
		return nil
	}

	snap := &serverOrderSnapshot{
		servers: make([]string, 0, len(elems)),
		tools:   make(map[string][]string, len(elems)),
		prompts: make(map[string][]string, len(elems)),
	}
	for _, e := range elems {
		obj, ok := e.(types.Object)
		if !ok || obj.IsNull() || obj.IsUnknown() {
			continue
		}
		attrs := obj.Attributes()
		id, ok := stringAttr(attrs, "server_id")
		if !ok {
			continue
		}
		snap.servers = append(snap.servers, id)
		if names := nestedNames(attrs, "updated_tools"); names != nil {
			snap.tools[id] = names
		}
		if names := nestedNames(attrs, "updated_prompts"); names != nil {
			snap.prompts[id] = names
		}
	}
	return snap
}

func stringAttr(attrs map[string]attr.Value, key string) (string, bool) {
	v, ok := attrs[key].(types.String)
	if !ok || v.IsNull() || v.IsUnknown() {
		return "", false
	}
	return v.ValueString(), true
}

// nestedNames returns the "name" of each element in a nested list attribute,
// or nil if the list is null/unknown or no element has a known name.
func nestedNames(attrs map[string]attr.Value, key string) []string {
	list, ok := attrs[key].(types.List)
	if !ok || list.IsNull() || list.IsUnknown() {
		return nil
	}
	var names []string
	for _, e := range list.Elements() {
		obj, ok := e.(types.Object)
		if !ok || obj.IsNull() || obj.IsUnknown() {
			continue
		}
		if name, ok := stringAttr(obj.Attributes(), "name"); ok {
			names = append(names, name)
		}
	}
	return names
}

// reorderServersJSON rewrites result.servers in an API response envelope so it
// matches snap. Responses without a servers array are returned unchanged.
func reorderServersJSON(data []byte, snap *serverOrderSnapshot) ([]byte, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}
	rawResult, ok := envelope["result"]
	if !ok || isJSONNull(rawResult) {
		return data, nil
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(rawResult, &result); err != nil {
		return nil, err
	}
	rawServers, ok := result["servers"]
	if !ok || isJSONNull(rawServers) {
		return data, nil
	}

	servers, err := reorderServers(rawServers, snap)
	if err != nil {
		return nil, err
	}
	result["servers"] = servers

	if envelope["result"], err = json.Marshal(result); err != nil {
		return nil, err
	}
	return json.Marshal(envelope)
}

func reorderServers(raw json.RawMessage, snap *serverOrderSnapshot) (json.RawMessage, error) {
	var servers []json.RawMessage
	if err := json.Unmarshal(raw, &servers); err != nil {
		return nil, err
	}

	ids := make([]string, len(servers))
	for i, s := range servers {
		var key struct {
			ServerID string `json:"server_id"`
		}
		if err := json.Unmarshal(s, &key); err != nil {
			return nil, err
		}
		ids[i] = key.ServerID
	}

	var prior []string
	if snap != nil {
		prior = snap.servers
	}
	order := orderByPrior(ids, prior, true)

	out := make([]json.RawMessage, len(servers))
	for dst, src := range order {
		s := servers[src]
		if snap != nil {
			var err error
			if s, err = reorderNestedByName(s, "updated_tools", snap.tools[ids[src]]); err != nil {
				return nil, err
			}
			if s, err = reorderNestedByName(s, "updated_prompts", snap.prompts[ids[src]]); err != nil {
				return nil, err
			}
		}
		out[dst] = s
	}
	return json.Marshal(out)
}

// reorderNestedByName reorders server[key] to follow prior (by "name").
// Elements with no prior position keep their API order after the matched ones.
func reorderNestedByName(server json.RawMessage, key string, prior []string) (json.RawMessage, error) {
	if len(prior) == 0 {
		return server, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(server, &fields); err != nil {
		return nil, err
	}
	raw, ok := fields[key]
	if !ok || isJSONNull(raw) {
		return server, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	names := make([]string, len(items))
	for i, it := range items {
		var n struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(it, &n); err != nil {
			return nil, err
		}
		names[i] = n.Name
	}

	order := orderByPrior(names, prior, false)
	out := make([]json.RawMessage, len(items))
	for dst, src := range order {
		out[dst] = items[src]
	}

	var err error
	if fields[key], err = json.Marshal(out); err != nil {
		return nil, err
	}
	return json.Marshal(fields)
}

// orderByPrior returns a permutation of indices into keys: keys present in
// prior come first in prior order, followed by the remaining keys (sorted when
// sortUnmatched is set, otherwise in their original order). Duplicate keys are
// matched to prior positions in encounter order. Runs in O(n log n).
func orderByPrior(keys, prior []string, sortUnmatched bool) []int {
	priorPos := make(map[string][]int, len(prior))
	for i, k := range prior {
		priorPos[k] = append(priorPos[k], i)
	}

	type ranked struct {
		idx     int
		matched bool
		pos     int
	}
	ranks := make([]ranked, len(keys))
	for i, k := range keys {
		r := ranked{idx: i}
		if ps := priorPos[k]; len(ps) > 0 {
			r.matched, r.pos = true, ps[0]
			priorPos[k] = ps[1:]
		}
		ranks[i] = r
	}

	sort.SliceStable(ranks, func(a, b int) bool {
		ra, rb := ranks[a], ranks[b]
		switch {
		case ra.matched && rb.matched:
			return ra.pos < rb.pos
		case ra.matched != rb.matched:
			return ra.matched
		case sortUnmatched:
			return keys[ra.idx] < keys[rb.idx]
		default:
			return false
		}
	})

	order := make([]int, len(ranks))
	for i, r := range ranks {
		order[i] = r.idx
	}
	return order
}

func isJSONNull(raw json.RawMessage) bool {
	return len(raw) == 0 || string(raw) == "null"
}

// serversResponseKeys is the subset of an API response needed to align prior
// state with it.
type serversResponseKeys struct {
	Result *struct {
		Servers *[]struct {
			ServerID       string           `json:"server_id"`
			UpdatedTools   *[]namedResponse `json:"updated_tools"`
			UpdatedPrompts *[]namedResponse `json:"updated_prompts"`
		} `json:"servers"`
	} `json:"result"`
}

type namedResponse struct {
	Name string `json:"name"`
}

// alignPriorServers rewrites m.Servers so that element i is the prior server
// whose server_id matches response server i (or an empty server if none
// does), and likewise for each server's updated_tools and updated_prompts by
// name. data must already be reordered with reorderServersJSON. This keeps
// apijson's positional merge of no_refresh fields (tool and prompt alias and
// description) on the element they belong to.
func alignPriorServers(ctx context.Context, data []byte, m *ZeroTrustAccessAIControlsMcpPortalModel) error {
	if m == nil || m.Servers.IsNull() || m.Servers.IsUnknown() {
		return nil
	}
	var keys serversResponseKeys
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}
	if keys.Result == nil || keys.Result.Servers == nil {
		return nil
	}

	prior, d := m.Servers.AsStructSliceT(ctx)
	if d.HasError() {
		return fmt.Errorf("read prior servers: %v", d)
	}
	if len(prior) == 0 {
		return nil
	}

	priorPos := make(map[string][]int, len(prior))
	for i, s := range prior {
		if s.ServerID.IsNull() || s.ServerID.IsUnknown() {
			continue
		}
		id := s.ServerID.ValueString()
		priorPos[id] = append(priorPos[id], i)
	}

	respServers := *keys.Result.Servers
	aligned := make([]ZeroTrustAccessAIControlsMcpPortalServersModel, len(respServers))
	for i, rs := range respServers {
		ps := priorPos[rs.ServerID]
		if len(ps) == 0 {
			continue // no prior server: leave empty so nothing is carried over
		}
		priorPos[rs.ServerID] = ps[1:]
		s := prior[ps[0]]
		s.UpdatedTools = alignByName(s.UpdatedTools, rs.UpdatedTools,
			func(t *ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel) types.String { return t.Name })
		s.UpdatedPrompts = alignByName(s.UpdatedPrompts, rs.UpdatedPrompts,
			func(p *ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel) types.String { return p.Name })
		aligned[i] = s
	}

	list, d := customfield.NewObjectList(ctx, aligned)
	if d.HasError() {
		return fmt.Errorf("build aligned servers: %v", d)
	}
	m.Servers = list
	return nil
}

// alignByName returns prior rearranged to match resp by name. Response
// elements without a prior match get an empty element. If either side is
// null, prior is returned unchanged.
func alignByName[T any](prior *[]*T, resp *[]namedResponse, name func(*T) types.String) *[]*T {
	if prior == nil || resp == nil {
		return prior
	}
	pos := make(map[string][]int, len(*prior))
	for i, p := range *prior {
		if p == nil {
			continue
		}
		n := name(p)
		if n.IsNull() || n.IsUnknown() {
			continue
		}
		pos[n.ValueString()] = append(pos[n.ValueString()], i)
	}
	out := make([]*T, len(*resp))
	for i, r := range *resp {
		if ps := pos[r.Name]; len(ps) > 0 {
			out[i] = (*prior)[ps[0]]
			pos[r.Name] = ps[1:]
		} else {
			out[i] = new(T)
		}
	}
	return &out
}

// The API never echoes a tool or prompt's alias and description under the
// keys it accepts them on. GET returns the portal-level override as
// portal_alias / portal_description, next to the server-level values it
// inherits as server_alias / server_description. alias and description are
// no_refresh, so apijson skips them on Read and ImportState: import lost them,
// and refresh kept prior state and hid changes made outside Terraform.
// hydratePortalOverrides fills them from the portal_* keys after decode,
// matched by server_id and name. A missing key means no portal override, so
// the value is null. server_* values are never copied: they belong to the MCP
// server resource, and writing them back would turn them into portal overrides.

type portalOverridesResponse struct {
	Result *struct {
		Servers *[]struct {
			ServerID       string           `json:"server_id"`
			UpdatedTools   []portalOverride `json:"updated_tools"`
			UpdatedPrompts []portalOverride `json:"updated_prompts"`
		} `json:"servers"`
	} `json:"result"`
}

type portalOverride struct {
	Name              string  `json:"name"`
	PortalAlias       *string `json:"portal_alias"`
	PortalDescription *string `json:"portal_description"`
}

type capabilityKey struct{ server, name string }

func hydratePortalOverrides(ctx context.Context, data []byte, m *ZeroTrustAccessAIControlsMcpPortalModel) error {
	if m == nil || m.Servers.IsNull() || m.Servers.IsUnknown() {
		return nil
	}
	var resp portalOverridesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return err
	}
	if resp.Result == nil || resp.Result.Servers == nil {
		return nil
	}

	tools := map[capabilityKey]portalOverride{}
	prompts := map[capabilityKey]portalOverride{}
	for _, s := range *resp.Result.Servers {
		for _, o := range s.UpdatedTools {
			k := capabilityKey{s.ServerID, o.Name}
			if _, seen := tools[k]; !seen {
				tools[k] = o
			}
		}
		for _, o := range s.UpdatedPrompts {
			k := capabilityKey{s.ServerID, o.Name}
			if _, seen := prompts[k]; !seen {
				prompts[k] = o
			}
		}
	}

	servers, d := m.Servers.AsStructSliceT(ctx)
	if d.HasError() {
		return fmt.Errorf("read decoded servers: %v", d)
	}
	for _, s := range servers {
		id := s.ServerID.ValueString()
		if s.UpdatedTools != nil {
			for _, t := range *s.UpdatedTools {
				if t != nil {
					o := tools[capabilityKey{id, t.Name.ValueString()}]
					t.Alias, t.Description = types.StringPointerValue(o.PortalAlias), types.StringPointerValue(o.PortalDescription)
				}
			}
		}
		if s.UpdatedPrompts != nil {
			for _, p := range *s.UpdatedPrompts {
				if p != nil {
					o := prompts[capabilityKey{id, p.Name.ValueString()}]
					p.Alias, p.Description = types.StringPointerValue(o.PortalAlias), types.StringPointerValue(o.PortalDescription)
				}
			}
		}
	}

	list, d := customfield.NewObjectList(ctx, servers)
	if d.HasError() {
		return fmt.Errorf("build hydrated servers: %v", d)
	}
	m.Servers = list
	return nil
}

// Portal responses merge each server's own tool and prompt overrides with the
// portal's into one updated_tools / updated_prompts list, matched by name
// (combineUpdatedInstructions in agw-config-api). enabled is the effective
// value. server_enabled and portal_enabled say which level set it, as the
// server_* and portal_* alias and description keys do. Writes store only the
// portal's list. Reading the merged list back as configuration made every
// plan remove the server's entries, and the next read merged them back in
// (GitHub #7407).
//
// portalOverridesJSON rewrites the response before it is reordered, aligned
// and decoded. It keeps an entry only when the portal set one of its values,
// and sets enabled from portal_enabled, or clears enabled when the portal
// leaves it to the server. A portal entry that sets only name has no portal_*
// key, so a refresh cannot see it. Create and Update also keep every planned
// name, so their result matches the plan.
//
// agw-config-api releases before 2026.11.2 send enabled without
// server_enabled or portal_enabled. The current API always sends one of them
// with enabled, so an entry with enabled and neither key comes from an older
// API and is kept as the portal's, as it was before.

// overridesSource selects which entries portalOverridesJSON keeps besides the
// portal-owned ones.
type overridesSource int

const (
	// refreshedOverrides (Read and ImportState) keeps portal-owned entries only.
	refreshedOverrides overridesSource = iota
	// writtenOverrides (Create and Update) also keeps every planned name.
	writtenOverrides
)

type overrideListKey struct{ server, list string }

// priorOverrideList is what a plan or prior state holds for one server's
// updated_tools or updated_prompts.
type priorOverrideList struct {
	names map[string]bool
	empty bool
}

func priorOverrideLists(ctx context.Context, m *ZeroTrustAccessAIControlsMcpPortalModel) (map[overrideListKey]priorOverrideList, error) {
	lists := make(map[overrideListKey]priorOverrideList)
	if m == nil || m.Servers.IsNull() || m.Servers.IsUnknown() {
		return lists, nil
	}
	servers, d := m.Servers.AsStructSliceT(ctx)
	if d.HasError() {
		return nil, fmt.Errorf("read prior servers: %v", d)
	}
	for _, s := range servers {
		id := s.ServerID.ValueString()
		addPriorOverrideList(lists, overrideListKey{id, "updated_tools"}, s.UpdatedTools,
			func(t *ZeroTrustAccessAIControlsMcpPortalServersUpdatedToolsModel) types.String { return t.Name })
		addPriorOverrideList(lists, overrideListKey{id, "updated_prompts"}, s.UpdatedPrompts,
			func(p *ZeroTrustAccessAIControlsMcpPortalServersUpdatedPromptsModel) types.String { return p.Name })
	}
	return lists, nil
}

func addPriorOverrideList[T any](lists map[overrideListKey]priorOverrideList, k overrideListKey, items *[]*T, name func(*T) types.String) {
	if items == nil {
		return
	}
	if _, seen := lists[k]; seen {
		return
	}
	names := make(map[string]bool, len(*items))
	for _, it := range *items {
		if it != nil {
			names[name(it).ValueString()] = true
		}
	}
	lists[k] = priorOverrideList{names: names, empty: len(*items) == 0}
}

// portalOverridesJSON keeps the portal's own entries in each server's
// updated_tools and updated_prompts. prior is the plan (Create, Update) or
// prior state (Read, ImportState). When a refresh leaves no entries, the list
// follows prior: an empty list stays empty, anything else is null, because
// the API reports both the same way.
func portalOverridesJSON(ctx context.Context, data []byte, prior *ZeroTrustAccessAIControlsMcpPortalModel, source overridesSource) ([]byte, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}
	rawResult, ok := envelope["result"]
	if !ok || isJSONNull(rawResult) {
		return data, nil
	}
	var result map[string]json.RawMessage
	if err := json.Unmarshal(rawResult, &result); err != nil {
		return nil, err
	}
	rawServers, ok := result["servers"]
	if !ok || isJSONNull(rawServers) {
		return data, nil
	}
	var servers []map[string]json.RawMessage
	if err := json.Unmarshal(rawServers, &servers); err != nil {
		return nil, err
	}

	lists, err := priorOverrideLists(ctx, prior)
	if err != nil {
		return nil, err
	}
	nonNull := servers[:0]
	for _, server := range servers {
		// A null entry names no server, so there is nothing to keep.
		if server == nil {
			continue
		}
		nonNull = append(nonNull, server)
		var id string
		if raw, ok := server["server_id"]; ok && !isJSONNull(raw) {
			if err := json.Unmarshal(raw, &id); err != nil {
				return nil, err
			}
		}
		for _, list := range []string{"updated_tools", "updated_prompts"} {
			p := lists[overrideListKey{id, list}]
			raw, ok := server[list]
			absent := !ok || isJSONNull(raw)
			var items []map[string]json.RawMessage
			if !absent {
				if err := json.Unmarshal(raw, &items); err != nil {
					return nil, err
				}
			}
			kept := make([]map[string]json.RawMessage, 0, len(items))
			for _, item := range items {
				if item == nil {
					continue
				}
				var name string
				if raw, ok := item["name"]; ok && !isJSONNull(raw) {
					if err := json.Unmarshal(raw, &name); err != nil {
						return nil, err
					}
				}
				legacy := hasJSONValue(item, "enabled") && !hasJSONValue(item, "server_enabled") && !hasJSONValue(item, "portal_enabled")
				owned := legacy || hasJSONValue(item, "portal_enabled") || hasJSONValue(item, "portal_alias") || hasJSONValue(item, "portal_description")
				if !owned && (source != writtenOverrides || !p.names[name]) {
					continue
				}
				switch {
				case hasJSONValue(item, "portal_enabled"):
					item["enabled"] = item["portal_enabled"]
				case !legacy:
					delete(item, "enabled")
				}
				kept = append(kept, item)
			}

			switch {
			case len(kept) > 0:
				if server[list], err = json.Marshal(kept); err != nil {
					return nil, err
				}
			case source == writtenOverrides && absent:
				// Nothing returned: the plan stands.
			case source == writtenOverrides || p.empty:
				server[list] = json.RawMessage("[]")
			default:
				// Set null even when the key is absent. The API omits it
				// when neither level has overrides, and an explicit null
				// clears prior state whatever apijson does with a missing
				// key.
				server[list] = json.RawMessage("null")
			}
		}
	}

	if result["servers"], err = json.Marshal(nonNull); err != nil {
		return nil, err
	}
	if envelope["result"], err = json.Marshal(result); err != nil {
		return nil, err
	}
	return json.Marshal(envelope)
}

func hasJSONValue(fields map[string]json.RawMessage, key string) bool {
	raw, ok := fields[key]
	return ok && !isJSONNull(raw)
}
