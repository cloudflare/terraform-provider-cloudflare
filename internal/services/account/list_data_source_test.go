package account_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/account"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// GET /accounts uses a page size of 20 when per_page is not sent.
const defaultAccountsPerPage = 20

func accountJSON(id, name string) string {
	return fmt.Sprintf(`{
		"id": %q,
		"name": %q,
		"type": "standard",
		"settings": {
			"enforce_twofactor": false,
			"api_access_enabled": null,
			"access_approval_expiry": null,
			"abuse_contact_email": null,
			"oauth_app_access_enabled": true
		},
		"legacy_flags": {"enterprise_zone_quota": {"maximum": 0, "current": 0, "available": 0}},
		"created_on": "2021-07-14T19:28:12.183476Z"
	}`, id, name)
}

func requestedPage(req *http.Request, name string, fallback int) int {
	value, err := strconv.Atoi(req.URL.Query().Get(name))
	if err != nil || value < 1 {
		return fallback
	}
	return value
}

// accountsResponse builds a response the way cf-www does: result_info.page
// and per_page echo the request, and total_pages is ceil(total_count/per_page).
func accountsResponse(page, perPage, total int, items []string) string {
	totalPages := (total + perPage - 1) / perPage
	return fmt.Sprintf(
		`{"result":[%s],"result_info":{"page":%d,"per_page":%d,"total_pages":%d,"count":%d,"total_count":%d},"success":true,"errors":[],"messages":[]}`,
		strings.Join(items, ","), page, perPage, totalPages, len(items), total,
	)
}

// An account-owned token sees only its own account, whatever page it asks for.
func accountOwnedTokenHandler(w http.ResponseWriter, req *http.Request) {
	page := requestedPage(req, "page", 1)
	perPage := requestedPage(req, "per_page", defaultAccountsPerPage)
	fmt.Fprint(w, accountsResponse(page, perPage, 1, []string{
		accountJSON("023e105f4ecef8ad9ca31a8372d0c353", "Example, Inc."),
	}))
}

// A user token pages through total accounts. A page past the end is empty.
func userTokenHandler(total int) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		page := requestedPage(req, "page", 1)
		perPage := requestedPage(req, "per_page", defaultAccountsPerPage)
		items := []string{}
		for index := (page - 1) * perPage; index < min(page*perPage, total); index++ {
			items = append(items, accountJSON(fmt.Sprintf("%032d", index), fmt.Sprintf("account-%d", index)))
		}
		fmt.Fprint(w, accountsResponse(page, perPage, total, items))
	}
}

func readAccountsList(t *testing.T, handler http.HandlerFunc, maxItems types.Int64) ([]string, int64) {
	t.Helper()
	ctx := context.Background()

	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if requests.Add(1) > 50 {
			t.Errorf("request %d: the data source keeps paging", requests.Load())
			fmt.Fprint(w, `{"result":[],"success":true,"errors":[],"messages":[]}`)
			return
		}
		if req.URL.Path != "/accounts" {
			t.Errorf("path = %q", req.URL.Path)
		}
		handler(w, req)
	}))
	defer server.Close()

	d := account.NewAccountsDataSource().(*account.AccountsDataSource)
	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", configureResp.Diagnostics)
	}

	schema := account.ListDataSourceSchema(ctx)
	configState := tfsdk.State{Schema: schema}
	model := account.AccountsDataSourceModel{
		Direction: types.StringNull(),
		Name:      types.StringNull(),
		MaxItems:  maxItems,
		Result:    customfield.NullObjectList[account.AccountsResultDataSourceModel](ctx),
	}
	if diags := configState.Set(ctx, &model); diags.HasError() {
		t.Fatalf("set config: %v", diags)
	}

	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: configState.Raw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read data source: %v", resp.Diagnostics)
	}
	var got account.AccountsDataSourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}
	results, diags := got.Result.AsStructSliceT(ctx)
	if diags.HasError() {
		t.Fatalf("decode result: %v", diags)
	}
	ids := make([]string, 0, len(results))
	for _, result := range results {
		ids = append(ids, result.ID.ValueString())
	}
	return ids, requests.Load()
}

func assertUniqueIDs(t *testing.T, ids []string) {
	t.Helper()
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("account %q listed twice", id)
		}
		seen[id] = true
	}
}

// GitHub #5298: with an account-owned token the API returns the same account
// on every page, with total_pages 1.
func TestAccountsListAccountOwnedToken(t *testing.T) {
	testCases := map[string]types.Int64{
		"max_items omitted": types.Int64Null(),
		"max_items 10":      types.Int64Value(10),
	}
	for name, maxItems := range testCases {
		t.Run(name, func(t *testing.T) {
			ids, requests := readAccountsList(t, accountOwnedTokenHandler, maxItems)

			if want := "023e105f4ecef8ad9ca31a8372d0c353"; strings.Join(ids, ",") != want {
				t.Errorf("ids = %v, want [%s]", ids, want)
			}
			if requests != 1 {
				t.Errorf("requests = %d, want 1", requests)
			}
		})
	}
}

// A user token still reads every page, and stops at total_pages.
func TestAccountsListUserToken(t *testing.T) {
	testCases := map[string]struct {
		total    int
		requests int64
	}{
		"short last page": {total: 45, requests: 3},
		"full last page":  {total: 40, requests: 2},
	}
	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			ids, requests := readAccountsList(t, userTokenHandler(tc.total), types.Int64Null())

			if len(ids) != tc.total {
				t.Fatalf("result count = %d, want %d", len(ids), tc.total)
			}
			assertUniqueIDs(t, ids)
			if requests != tc.requests {
				t.Errorf("requests = %d, want %d", requests, tc.requests)
			}
		})
	}
}

// max_items still caps the result across pages.
func TestAccountsListMaxItems(t *testing.T) {
	ids, requests := readAccountsList(t, userTokenHandler(45), types.Int64Value(25))

	if len(ids) != 25 {
		t.Fatalf("result count = %d, want 25", len(ids))
	}
	assertUniqueIDs(t, ids)
	if requests != 2 {
		t.Errorf("requests = %d, want 2", requests)
	}
}
