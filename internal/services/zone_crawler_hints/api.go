// This file is intentionally NOT code-generated.

package zone_crawler_hints

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/logging"
)

// Crawler Hints is missing from the OpenAPI spec, so the SDK has no method for
// it. These are the calls the dashboard makes: the setting is a zone flag, read
// with every other flag of the zone and written through a change request.
const crawlerHintsFeature = "crawlhints_enabled"

// confirmDelays are the waits before each read that checks a write took effect.
var confirmDelays = []time.Duration{0, time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second}

type zoneFlagsResponse struct {
	Result struct {
		Cache struct {
			// A pointer tells a flag that is off from one the API did not return.
			CrawlerHintsEnabled *bool `json:"crawlhints_enabled"`
		} `json:"cache"`
	} `json:"result"`
}

type flagChangeRequest struct {
	Feature string `json:"feature"`
	Value   bool   `json:"value"`
}

func getCrawlerHints(ctx context.Context, client *cloudflare.Client, zoneID string) (bool, error) {
	var flags zoneFlagsResponse
	err := client.Get(
		ctx,
		fmt.Sprintf("zones/%s/flags", zoneID),
		nil,
		&flags,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		return false, err
	}
	enabled := flags.Result.Cache.CrawlerHintsEnabled
	if enabled == nil {
		return false, fmt.Errorf("the flags of zone %s do not include cache.%s", zoneID, crawlerHintsFeature)
	}
	return *enabled, nil
}

func setCrawlerHints(ctx context.Context, client *cloudflare.Client, zoneID string, enabled bool) error {
	return client.Post(
		ctx,
		fmt.Sprintf("zones/%s/flags/products/cache/changes", zoneID),
		flagChangeRequest{Feature: crawlerHintsFeature, Value: enabled},
		nil,
		option.WithMiddleware(logging.Middleware(ctx)),
	)
}

// confirmCrawlerHints reads the setting until it has the wanted value. The API
// records a write as a change with its own status, so an accepted request does
// not prove that the setting changed.
func confirmCrawlerHints(ctx context.Context, client *cloudflare.Client, zoneID string, want bool) error {
	for _, delay := range confirmDelays {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		got, err := getCrawlerHints(ctx, client, zoneID)
		if err != nil {
			return err
		}
		if got == want {
			return nil
		}
	}
	return fmt.Errorf("the API accepted the change, but still reports enabled = %t", !want)
}

func isNotFound(err error) bool {
	var apiErr *cloudflare.Error
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// writeErrorDetail explains the refusal that API tokens get from the write
// endpoint, which otherwise reads like a missing permission.
func writeErrorDetail(err error) string {
	var apiErr *cloudflare.Error
	if !errors.As(err, &apiErr) || !isAuthError(apiErr) {
		return err.Error()
	}
	return err.Error() + "\n\nCloudflare may refuse API tokens on this endpoint, whatever their permissions. " +
		"Configure the provider with `api_key` and `email`, and without an API token, or change the setting in " +
		"the dashboard (Caching > Configuration) and import it."
}

func isAuthError(err *cloudflare.Error) bool {
	switch err.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusMethodNotAllowed:
		return true
	}
	for _, e := range err.Errors {
		// 10000: authentication error. 10405: method not allowed for this
		// authentication scheme.
		if e.Code == 10000 || e.Code == 10405 {
			return true
		}
	}
	return false
}
