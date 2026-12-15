package dns_record

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zones"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
)

// Once a zone is deleted, the API answers GET and DELETE on its DNS records with
// 403 code 10000 ("Authentication error"), not 404. Left alone, every refresh
// and destroy of those records fails and only `terraform state rm` gets out.
// A bad or under-scoped token returns the same 403, so a 403 alone
// must never drop a record from state. Instead, on a 403 we ask for the zone
// itself and treat the record as gone only when the API says the zone does not
// exist. If that check is itself denied or fails for any other reason, the
// original error stands.
//
// A deleted zone is kept for about 7 days before it is purged. Re-adding the
// same zone name in the same account within that window revives the zone with
// the same ID and its old DNS records, so the warning tells users to import
// them rather than create them again.

const deletedZoneSummary = "Zone not found"

func deletedZoneDetail(zoneID string) string {
	return fmt.Sprintf(
		"Zone %s appears to have been deleted, so this DNS record is no longer reachable through the API. "+
			"The record will be removed from Terraform state.\n\n"+
			"If the zone is added back to the same account within about 7 days, Cloudflare restores it "+
			"with its old DNS records. Import those records with `terraform import` instead of creating them again.",
		zoneID,
	)
}

// zoneGone reports whether zoneID definitely no longer exists.
func zoneGone(ctx context.Context, client *cloudflare.Client, zoneID string) bool {
	if zoneID == "" {
		return false
	}
	_, err := client.Zones.Get(
		ctx,
		zones.ZoneGetParams{ZoneID: cloudflare.F(zoneID)},
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	return isZoneNotFound(err)
}

// isZoneNotFound reports whether err from GET /zones/{zone_id} means the zone
// does not exist, as opposed to the token not being allowed to see it:
//   - 400, code 1001 "Invalid zone identifier": the zone was deleted or purged.
//   - 403, code 9109 "Invalid zone identifier": no zone with that ID ever existed.
//   - 403, code 9109 "Unauthorized to access requested resource": the token
//     can't access the zone, which may still exist. This must not count.
//
// Only the message tells the two 9109 cases apart.
func isZoneNotFound(err error) bool {
	var apiErr *cloudflare.Error
	if !errors.As(err, &apiErr) {
		return false
	}
	if apiErr.StatusCode == 404 {
		return true
	}
	for _, e := range apiErr.Errors {
		if (e.Code == 9109 || e.Code == 1001) && strings.EqualFold(strings.TrimSpace(e.Message), "Invalid zone identifier") {
			return true
		}
	}
	return false
}

func apiStatus(err error) int {
	var apiErr *cloudflare.Error
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode
	}
	return 0
}
