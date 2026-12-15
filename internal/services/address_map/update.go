// This file is intentionally NOT code-generated.

package address_map

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/addressing"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// update changes an address map in place. PATCH /address_maps/{id} accepts only
// description, default_sni and enabled, and rejects any other member, so ips and
// memberships change through their own endpoints, as the v4 provider did:
//
//	PUT/DELETE /address_maps/{id}/ips/{ip}
//	PUT/DELETE /address_maps/{id}/zones/{zone_id}
//	PUT/DELETE /address_maps/{id}/accounts/{account_id}
//
// The order matters. A membership can't be added to a map with no IPs, and the
// last IP can't be removed while memberships remain, so IPs are added first and
// removed last.
func (r *AddressMapResource) update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state *AddressMapModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	accountID := state.AccountID.ValueString()
	mapID := state.ID.ValueString()

	err := r.patchScalars(ctx, accountID, mapID, plan, state)
	if err == nil {
		err = r.applyListChanges(ctx, accountID, mapID, plan, state)
	}
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		// Some changes may have been made. Record what the API has now, so the
		// next plan starts from it. On failure the prior state stays.
		if refreshed, refreshErr := r.get(ctx, accountID, mapID, plan, false /* keepPlanned */); refreshErr == nil {
			resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
		}
		return
	}

	refreshed, err := r.get(ctx, accountID, mapID, plan, true /* keepPlanned */)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, refreshed)...)
}

func (r *AddressMapResource) patchScalars(ctx context.Context, accountID, mapID string, plan, state *AddressMapModel) error {
	scalars := *plan
	scalars.IPs = state.IPs
	scalars.Memberships = state.Memberships
	body, err := scalars.MarshalJSONForUpdate(*state)
	if err != nil {
		return err
	}
	if string(body) == "{}" {
		return nil
	}
	_, err = r.client.Addressing.AddressMaps.Edit(
		ctx,
		mapID,
		addressing.AddressMapEditParams{AccountID: cloudflare.F(accountID)},
		option.WithRequestBody("application/json", body),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	return err
}

func (r *AddressMapResource) applyListChanges(ctx context.Context, accountID, mapID string, plan, state *AddressMapModel) error {
	addIPs, removeIPs := setDiff(state.IPs, plan.IPs, ipKey)
	addMembers, removeMembers := setDiff(state.Memberships, plan.Memberships, membershipKey)

	for _, ip := range addIPs {
		_, err := r.client.Addressing.AddressMaps.IPs.Update(ctx, mapID, ip.ValueString(),
			addressing.AddressMapIPUpdateParams{AccountID: cloudflare.F(accountID)},
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		if err != nil && !isAPIError(err, http.StatusBadRequest, "address_map_ip_exists") {
			return err
		}
	}
	for _, m := range addMembers {
		if err := r.putMembership(ctx, accountID, mapID, m); err != nil {
			return err
		}
	}
	for _, m := range removeMembers {
		if err := r.deleteMembership(ctx, accountID, mapID, m); err != nil && !isAPIError(err, http.StatusNotFound, "") {
			return err
		}
	}
	for _, ip := range removeIPs {
		_, err := r.client.Addressing.AddressMaps.IPs.Delete(ctx, mapID, ip.ValueString(),
			addressing.AddressMapIPDeleteParams{AccountID: cloudflare.F(accountID)},
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		if err != nil && !isAPIError(err, http.StatusNotFound, "") {
			return err
		}
	}
	return nil
}

// A zone PUT moves the zone from another map in one transaction, so it's safe to
// run before the zone is removed elsewhere.
func (r *AddressMapResource) putMembership(ctx context.Context, accountID, mapID string, m *AddressMapMembershipsModel) error {
	identifier := m.Identifier.ValueString()
	switch strings.ToLower(m.Kind.ValueString()) {
	case "zone":
		return r.client.Put(ctx, zoneMembershipPath(accountID, mapID, identifier), nil, nil,
			option.WithMiddleware(logging.Middleware(ctx)))
	case "account":
		_, err := r.client.Addressing.AddressMaps.Accounts.Update(ctx, mapID, identifier,
			addressing.AddressMapAccountUpdateParams{AccountID: cloudflare.F(accountID)},
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		return err
	}
	return fmt.Errorf("unsupported membership kind %q", m.Kind.ValueString())
}

func (r *AddressMapResource) deleteMembership(ctx context.Context, accountID, mapID string, m *AddressMapMembershipsModel) error {
	identifier := m.Identifier.ValueString()
	switch strings.ToLower(m.Kind.ValueString()) {
	case "zone":
		return r.client.Delete(ctx, zoneMembershipPath(accountID, mapID, identifier), nil, nil,
			option.WithMiddleware(logging.Middleware(ctx)))
	case "account":
		_, err := r.client.Addressing.AddressMaps.Accounts.Delete(ctx, mapID, identifier,
			addressing.AddressMapAccountDeleteParams{AccountID: cloudflare.F(accountID)},
			option.WithMiddleware(logging.Middleware(ctx)),
		)
		return err
	}
	return fmt.Errorf("unsupported membership kind %q", m.Kind.ValueString())
}

// cloudflare-go v7 has no zone membership methods: the spec renamed the path
// parameter to {member_zone_id} and the Stainless config still names the old one.
// Until the SDK has them again, call the path directly.
func zoneMembershipPath(accountID, mapID, zoneID string) string {
	return fmt.Sprintf("accounts/%s/addressing/address_maps/%s/zones/%s",
		url.PathEscape(accountID), url.PathEscape(mapID), url.PathEscape(zoneID))
}

// get reads the address map back after an update. prior is the plan, so the
// configured order and spelling of ips and memberships carry over. After a
// successful update, keepPlanned keeps the planned description, default_sni and
// enabled, as the generated Update did. After a failed one, every attribute
// comes from the API.
func (r *AddressMapResource) get(ctx context.Context, accountID, mapID string, prior *AddressMapModel, keepPlanned bool) (*AddressMapModel, error) {
	res := new(http.Response)
	_, err := r.client.Addressing.AddressMaps.Get(
		ctx,
		mapID,
		addressing.AddressMapGetParams{AccountID: cloudflare.F(accountID)},
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		return nil, err
	}
	bytes, _ := io.ReadAll(res.Body)

	env := AddressMapResultEnvelope{*prior}
	// refreshFromResponse sets the lists. Clearing them keeps the decoder from
	// merging the response into the plan's own elements.
	env.Result.IPs = nil
	env.Result.Memberships = nil
	decode := apijson.Unmarshal
	if keepPlanned {
		decode = apijson.UnmarshalComputed
	}
	if err := decode(bytes, &env); err != nil {
		return nil, err
	}
	if diags := refreshFromResponse(bytes, prior, &env.Result); diags.HasError() {
		return nil, fmt.Errorf("decoding the address map response: %v", diags)
	}
	return &env.Result, nil
}

// modifyPlan rejects an IP change on a map whose IPs the API won't modify
// (can_modify_ips = false, as on Cloudflare-managed maps), at plan time instead
// of partway through apply. It reads single attributes, because ips may be
// unknown at plan time and the model can't hold an unknown list.
func (r *AddressMapResource) modifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	var canModifyIPs types.Bool
	var stateIPs, planIPs types.List
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("can_modify_ips"), &canModifyIPs)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("ips"), &stateIPs)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("ips"), &planIPs)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if canModifyIPs.IsNull() || canModifyIPs.ValueBool() || planIPs.IsUnknown() {
		return
	}
	have, want := listStrings(stateIPs), listStrings(planIPs)
	for _, ip := range want {
		if ip.IsUnknown() {
			return
		}
	}
	if add, remove := setDiff(&have, &want, ipKey); len(add) > 0 || len(remove) > 0 {
		resp.Diagnostics.AddAttributeError(path.Root("ips"), "IPs can't be modified on this address map",
			"The address map has can_modify_ips = false, so the API rejects adding or removing IPs. This is the case for Cloudflare-managed maps.")
	}
}

func listStrings(list types.List) []types.String {
	out := make([]types.String, 0, len(list.Elements()))
	for _, element := range list.Elements() {
		if s, ok := element.(types.String); ok {
			out = append(out, s)
		}
	}
	return out
}

// setDiff returns the items in want and not in have, and the items in have and
// not in want, compared by key.
func setDiff[T any](have, want *[]T, key func(T) string) (add, remove []T) {
	index := func(items *[]T) map[string]bool {
		keys := map[string]bool{}
		if items != nil {
			for _, item := range *items {
				keys[key(item)] = true
			}
		}
		return keys
	}
	haveKeys, wantKeys := index(have), index(want)
	if want != nil {
		for _, item := range *want {
			if k := key(item); !haveKeys[k] {
				haveKeys[k] = true
				add = append(add, item)
			}
		}
	}
	if have != nil {
		for _, item := range *have {
			if k := key(item); !wantKeys[k] {
				wantKeys[k] = true
				remove = append(remove, item)
			}
		}
	}
	return add, remove
}

func isAPIError(err error, status int, message string) bool {
	var apiErr *cloudflare.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != status {
		return false
	}
	if message == "" {
		return true
	}
	for _, e := range apiErr.Errors {
		if e.Message == message {
			return true
		}
	}
	return false
}
