// This file is intentionally NOT code-generated.

package mtls_certificate

import (
	"context"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// privateStateKeyImportedNullPrivateKey marks a certificate whose null
// private_key came from import, since the API never returns the key. A key
// configured for such a certificate is stored without replacing it. A
// certificate created without a key is replaced, so the API gets the key.
const privateStateKeyImportedNullPrivateKey = "imported_null_private_key"

func markImportedNullPrivateKey(ctx context.Context, resp *resource.ImportStateResponse) diag.Diagnostics {
	return resp.Private.SetKey(ctx, privateStateKeyImportedNullPrivateKey, []byte("true"))
}

// writeOnlyAfterImport names the attributes ModifyPlan may adopt from the
// config while state has them null.
func writeOnlyAfterImport(ctx context.Context, req resource.ModifyPlanRequest) []string {
	if utils.HasPrivateStateKey(ctx, req.Private, privateStateKeyImportedNullPrivateKey) {
		return []string{"private_key"}
	}
	return nil
}

// storeImportedPrivateKey stores a key configured after import and clears the
// mark, so a later key change replaces the certificate.
func storeImportedPrivateKey(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if !utils.HasPrivateStateKey(ctx, req.Private, privateStateKeyImportedNullPrivateKey) {
		return
	}
	utils.StoreWriteOnlyFromPlan(ctx, req, resp, "private_key")
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.Private.SetKey(ctx, privateStateKeyImportedNullPrivateKey, nil)...)
}
