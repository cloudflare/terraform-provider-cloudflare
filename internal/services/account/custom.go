package account

import (
	"context"
	"fmt"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/apijson"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/accounts"
	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// newAccountParams returns the create parameters with a fresh Idempotency-Key.
// The API requires the header to create a standalone account. The key is made
// once per Create call, so the SDK's retries of that request reuse it and can't
// create a second account.
func newAccountParams() (accounts.AccountNewParams, error) {
	key, err := uuid.GenerateUUID()
	if err != nil {
		return accounts.AccountNewParams{}, err
	}
	return accounts.AccountNewParams{IdempotencyKey: cloudflare.F(key)}, nil
}

// requiresReplaceIfConfiguredUnlessImported is the plan modifier for
// standalone. The API takes standalone only on create, accepts only true, and
// never returns it.
//
//   - A configured false is an error, since the API rejects it.
//   - A configured value that differs from a non-null prior value replaces the
//     account, as RequiresReplaceIfConfigured did.
//   - A null prior value means the value was never recorded, as after an
//     import. An account with no parent organization is already standalone,
//     so it updates in place: replacing it would delete the account to record
//     a create-time flag. An account in an organization still replaces.
func requiresReplaceIfConfiguredUnlessImported() planmodifier.Bool {
	return standalonePlanModifier{}
}

type standalonePlanModifier struct{}

const standalonePlanModifierDescription = "Requires replacement when a configured value changes, except when the prior value is null and the account has no parent organization, as after importing a standalone account. Only true is accepted."

func (standalonePlanModifier) Description(context.Context) string {
	return standalonePlanModifierDescription
}

func (standalonePlanModifier) MarkdownDescription(context.Context) string {
	return standalonePlanModifierDescription
}

func (standalonePlanModifier) PlanModifyBool(ctx context.Context, req planmodifier.BoolRequest, resp *planmodifier.BoolResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if !req.ConfigValue.ValueBool() {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid standalone value", "standalone can only be set to true. Omit it to create the account in an organization.")
		return
	}
	// Creating or destroying the resource.
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	if req.PlanValue.Equal(req.StateValue) {
		return
	}
	if !req.StateValue.IsNull() {
		resp.RequiresReplace = true
		return
	}

	inOrganization, diags := stateHasParentOrganization(ctx, req.State)
	resp.Diagnostics.Append(diags...)
	resp.RequiresReplace = inOrganization
}

// stateHasParentOrganization reports whether the prior state places the
// account in an organization. unit.id is set from managed_by.parent_org_id on
// every read.
func stateHasParentOrganization(ctx context.Context, state tfsdk.State) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	for _, p := range []path.Path{path.Root("unit").AtName("id"), path.Root("managed_by").AtName("parent_org_id")} {
		var v types.String
		diags.Append(state.GetAttribute(ctx, p, &v)...)
		if diags.HasError() {
			return false, diags
		}
		if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
			return true, diags
		}
	}
	return false, diags
}

func (m *AccountModel) marshalCustom() (data []byte, err error) {
	return apijson.MarshalRoot(m)
}

func (m *AccountModel) marshalCustomForUpdate(state AccountModel) (data []byte, err error) {
	// Removing type data that is no longer accepted by the API
	savedType := m.Type
	m.Type = types.StringNull()
	// standalone is create-only and the update endpoint doesn't take it. Clear
	// it on both sides so the body has neither a value nor an explicit null.
	savedStandalone := m.Standalone
	m.Standalone = types.BoolNull()
	state.Standalone = types.BoolNull()
	bytes, err := m.MarshalJSONForUpdate(state)
	// Adding them back
	m.Type = savedType
	m.Standalone = savedStandalone
	return bytes, err
}

func unmarshalCustom(ctx context.Context, bytes []byte, configuredModel *AccountModel) (*AccountModel, error) {
	var env AccountResultEnvelope
	if err := apijson.Unmarshal(bytes, &env); err != nil {
		return nil, err
	}
	result := &env.Result

	// The API never returns standalone, so keep the planned or prior value.
	result.Standalone = types.BoolNull()
	if configuredModel != nil && !configuredModel.Standalone.IsUnknown() {
		result.Standalone = configuredModel.Standalone
	}

	return parseUnitAndManagedBy(ctx, bytes, result)
}

func parseUnitAndManagedBy(ctx context.Context, bytes []byte, result *AccountModel) (*AccountModel, error) {
	// Manually extract parent_org_id from the response JSON
	var fullResponse struct {
		Result struct {
			ManagedBy struct {
				ParentOrgID types.String `json:"parent_org_id"`
			} `json:"managed_by"`
		} `json:"result"`
	}

	if err := apijson.Unmarshal(bytes, &fullResponse); err != nil {
		return nil, err
	}

	// Direct mapping: Whenever parent_org_id is not null, map it to unit.id
	if !fullResponse.Result.ManagedBy.ParentOrgID.IsNull() {
		unit := AccountUnitModel{
			ID: fullResponse.Result.ManagedBy.ParentOrgID,
		}

		unitAttrTypes := map[string]attr.Type{"id": types.StringType}
		unitObj, diags := types.ObjectValueFrom(ctx, unitAttrTypes, unit)
		if diags.HasError() {
			return nil, fmt.Errorf("failed to create unit object: %s", diags.Errors())
		}

		result.Unit.ObjectValue = unitObj
	}

	return result, nil
}
