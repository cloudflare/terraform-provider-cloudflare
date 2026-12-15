package user_group_members

import (
	"context"
	"slices"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/iam"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// removeAllMembers removes all members from a user group by calling PUT with
// an empty array. This is a single efficient API call that removes all members
// regardless of count. The user group itself is not affected.
//
// Used by the Delete implementation to support:
//
//	terraform destroy -target cloudflare_user_group_members.xxx
//
// This matches the pattern used by cloud_connector_rules (PR #5559).
func removeAllMembers(ctx context.Context, r *UserGroupMembersResource, accountID, userGroupID string, resp *resource.DeleteResponse) {
	_, err := r.client.IAM.UserGroups.Members.Update(
		ctx,
		userGroupID,
		iam.UserGroupMemberUpdateParams{
			AccountID: cloudflare.F(accountID),
		},
		option.WithRequestBody("application/json", []byte(`[]`)),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		resp.Diagnostics.AddError("failed to make http request", err.Error())
		return
	}
}

// normalizeMembers ensures the members field is always an empty list rather than nil
// when the API returns no members. This prevents null-vs-empty-list drift where:
//   - User config: members = []
//   - API response: "result": null (or missing)
//   - Without fix: state = null, plan shows "+ members = []" → persistent drift
//   - With fix: state = [], plan shows no drift
//
// Must be called after every unmarshal in Create, Update, and Read.
func normalizeMembers(m *UserGroupMembersModel) {
	if m == nil {
		return
	}
	if m.Members == nil {
		empty := []*UserGroupMembersMembersModel{}
		m.Members = &empty
	}
}

// unmarshalMembersCustom wraps the standard unmarshal with normalization to handle
// the null-vs-empty-list case in API responses, and keeps the prior member
// order.
//
// Used by the Read method to ensure consistent state representation.
func unmarshalMembersCustom(data []byte, configuredModel *UserGroupMembersModel) (*UserGroupMembersModel, error) {
	priorIDs := memberIDs(configuredModel.Members)
	env := UserGroupMembersResultEnvelope{configuredModel.Members}
	if err := apijson.Unmarshal(data, &env); err != nil {
		return nil, err
	}

	configuredModel.Members = env.Result
	normalizeMembers(configuredModel)
	reorderMembers(configuredModel.Members, priorIDs)
	return configuredModel, nil
}

func memberIDs(members *[]*UserGroupMembersMembersModel) []string {
	if members == nil {
		return nil
	}
	ids := make([]string, 0, len(*members))
	for _, m := range *members {
		ids = append(ids, memberID(m))
	}
	return ids
}

func memberID(m *UserGroupMembersMembersModel) string {
	if m == nil {
		return ""
	}
	return m.ID.ValueString()
}

// reorderMembers puts members in the order of priorIDs. The API returns a
// group's members sorted by email, not in the order they were sent, and
// members is a list, so without this any other config order planned an update
// on every run (GitHub #7097). Members the prior state doesn't have go last,
// in the API's order, so a member added outside Terraform still shows.
//
// Create and Update don't need this: they decode with UnmarshalComputed, which
// leaves the planned member IDs alone.
func reorderMembers(members *[]*UserGroupMembersMembersModel, priorIDs []string) {
	if members == nil || len(*members) == 0 || len(priorIDs) == 0 {
		return
	}
	position := make(map[string]int, len(priorIDs))
	for i, id := range priorIDs {
		if _, ok := position[id]; !ok {
			position[id] = i
		}
	}
	slices.SortStableFunc(*members, func(a, b *UserGroupMembersMembersModel) int {
		posA, okA := position[memberID(a)]
		posB, okB := position[memberID(b)]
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
