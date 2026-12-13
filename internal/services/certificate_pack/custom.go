package certificate_pack

import (
	"context"
	"fmt"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

const certificatePackStatusDeletionTimedOut = "deletion_timed_out"

func isDeletedCertificatePackStatus(status string) bool {
	switch status {
	case "deleted", "pending_deletion", certificatePackStatusDeletionTimedOut:
		return true
	default:
		return false
	}
}

// deletedCertificatePackWarning returns the summary and detail of the warning
// Read adds when it drops a deleted pack from state. A pack in
// deletion_timed_out never finished deleting, so it may still exist.
func deletedCertificatePackWarning(zoneID, id, status string) (string, string) {
	if status != certificatePackStatusDeletionTimedOut {
		return "Resource deleted", "The resource is deleted on the server and will be removed from state."
	}
	return "Certificate pack deletion timed out",
		fmt.Sprintf("Cloudflare reports certificate pack %[2]s in zone %[1]s with status %[3]q. "+
			"Its deletion timed out on Cloudflare's side, so the pack may still exist. "+
			"It will be removed from Terraform state. If it is still in your configuration, the next apply creates a new certificate pack. "+
			"Check for the old pack on the Edge Certificates page of the Cloudflare dashboard or with GET /zones/%[1]s/ssl/certificate_packs/%[2]s, "+
			"and delete it from the dashboard or with DELETE /zones/%[1]s/ssl/certificate_packs/%[2]s.",
			zoneID, id, status)
}

// preserveCertificateUploadedOn keeps the uploaded_on that state already holds
// for each certificate id. For managed packs the API has no upload time and
// returns the time of the request instead, so the value changes on every read.
// An upload time never changes for a given certificate, so the stored value is
// kept. A null from the API is taken as is.
func preserveCertificateUploadedOn(ctx context.Context, data, state *CertificatePackModel) diag.Diagnostics {
	if data.Certificates.IsNullOrUnknown() || state.Certificates.IsNullOrUnknown() {
		return nil
	}
	prior, diags := state.Certificates.AsStructSliceT(ctx)
	if diags.HasError() {
		return diags
	}
	certs, d := data.Certificates.AsStructSliceT(ctx)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}

	priorByID := make(map[string]CertificatePackCertificatesModel, len(prior))
	for _, c := range prior {
		if !c.ID.IsNull() && !c.ID.IsUnknown() {
			priorByID[c.ID.ValueString()] = c
		}
	}

	changed := false
	for i, c := range certs {
		if c.UploadedOn.IsNull() || c.UploadedOn.IsUnknown() {
			continue
		}
		p, ok := priorByID[c.ID.ValueString()]
		if !ok || p.UploadedOn.IsNull() || p.UploadedOn.IsUnknown() || p.UploadedOn.Equal(c.UploadedOn) {
			continue
		}
		certs[i].UploadedOn = p.UploadedOn
		changed = true
	}
	if !changed {
		return diags
	}

	list, d := customfield.NewObjectList(ctx, certs)
	diags.Append(d...)
	if diags.HasError() {
		return diags
	}
	data.Certificates = list
	return diags
}
