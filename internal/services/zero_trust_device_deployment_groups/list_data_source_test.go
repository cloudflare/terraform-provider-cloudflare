package zero_trust_device_deployment_groups_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/option"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/customfield"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/services/zero_trust_device_deployment_groups"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The response the reporter of GitHub #7422 got for
// ?page=2&per_page=1: both groups, on page 1, with per_page 50.
const reporterDeploymentGroupsResponse = `{
	"success": true,
	"errors": [],
	"messages": [],
	"result": [
		{
			"id": "019a2c4e-8f1b-7c3d-9e2a-1b2c3d4e5f60",
			"name": "tf-test-ci-ring1",
			"version_config": [{"target_environment": "windows", "version": "2026.5.234.0"}],
			"policy_ids": ["6d1f0b8e-2a4c-4e8f-9b3d-5c7a9e1f2b4d"],
			"created_at": "2026-10-18T15:58:12.481203Z",
			"updated_at": "2026-10-18T15:58:12.481203Z"
		},
		{
			"id": "019a2c4e-6a0d-7b2e-8f19-0a1b2c3d4e5f",
			"name": "tf-test-ci-ring0",
			"version_config": [{"target_environment": "macos", "version": "2026.5.234.0"}],
			"created_at": "2026-10-18T15:57:40.102938Z",
			"updated_at": "2026-10-18T15:57:40.102938Z"
		}
	],
	"result_info": {"count": 2, "page": 1, "per_page": 50, "total_count": 2, "total_pages": 1}
}`

func deploymentGroupJSON(index int) string {
	return fmt.Sprintf(`{
		"id": "019a2c4e-0000-7000-8000-%012d",
		"name": "group-%d",
		"version_config": [{"target_environment": "windows", "version": "2026.5.234.0"}],
		"created_at": "2026-10-18T15:57:40.102938Z",
		"updated_at": "2026-10-18T15:57:40.102938Z"
	}`, index, index)
}

func deploymentGroupsResponse(page, perPage, from, to, total int) string {
	items := []string{}
	for index := from; index < to; index++ {
		items = append(items, deploymentGroupJSON(index))
	}
	totalPages := (total + perPage - 1) / perPage
	return fmt.Sprintf(
		`{"success":true,"errors":[],"messages":[],"result":[%s],"result_info":{"count":%d,"page":%d,"per_page":%d,"total_count":%d,"total_pages":%d}}`,
		strings.Join(items, ","), len(items), page, perPage, total, totalPages,
	)
}

func readDeploymentGroupsList(t *testing.T, handler http.HandlerFunc, maxItems types.Int64) (zero_trust_device_deployment_groups.ZeroTrustDeviceDeploymentGroupsListDataSourceModel, int64) {
	t.Helper()
	ctx := context.Background()

	var requests atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if requests.Add(1) > 50 {
			t.Errorf("request %d: the data source keeps paging", requests.Load())
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"success":true,"errors":[],"messages":[],"result":[]}`)
			return
		}
		if req.URL.Path != "/accounts/account-id/devices/deployment-groups" {
			t.Errorf("path = %q", req.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		handler(w, req)
	}))
	defer server.Close()

	d := zero_trust_device_deployment_groups.NewZeroTrustDeviceDeploymentGroupsListDataSource().(*zero_trust_device_deployment_groups.ZeroTrustDeviceDeploymentGroupsListDataSource)
	client := cloudflare.NewClient(option.WithBaseURL(server.URL), option.WithAPIToken("test-token"))
	configureResp := &datasource.ConfigureResponse{}
	d.Configure(ctx, datasource.ConfigureRequest{ProviderData: client}, configureResp)
	if configureResp.Diagnostics.HasError() {
		t.Fatalf("configure data source: %v", configureResp.Diagnostics)
	}

	schema := zero_trust_device_deployment_groups.ListDataSourceSchema(ctx)
	configState := tfsdk.State{Schema: schema}
	model := zero_trust_device_deployment_groups.ZeroTrustDeviceDeploymentGroupsListDataSourceModel{
		AccountID: types.StringValue("account-id"),
		MaxItems:  maxItems,
		Result:    customfield.NullObjectList[zero_trust_device_deployment_groups.ZeroTrustDeviceDeploymentGroupsListResultDataSourceModel](ctx),
	}
	if diags := configState.Set(ctx, &model); diags.HasError() {
		t.Fatalf("set config: %v", diags)
	}

	resp := &datasource.ReadResponse{State: tfsdk.State{Schema: schema}}
	d.Read(ctx, datasource.ReadRequest{Config: tfsdk.Config{Schema: schema, Raw: configState.Raw}}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read data source: %v", resp.Diagnostics)
	}
	var got zero_trust_device_deployment_groups.ZeroTrustDeviceDeploymentGroupsListDataSourceModel
	if diags := resp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("get state: %v", diags)
	}
	return got, requests.Load()
}

func resultNames(t *testing.T, model zero_trust_device_deployment_groups.ZeroTrustDeviceDeploymentGroupsListDataSourceModel) []string {
	t.Helper()
	results, diags := model.Result.AsStructSliceT(context.Background())
	if diags.HasError() {
		t.Fatalf("decode result: %v", diags)
	}
	names := make([]string, 0, len(results))
	for _, result := range results {
		names = append(names, result.Name.ValueString())
	}
	return names
}

// The API ignores page, so every request returns the same short page.
func TestZeroTrustDeviceDeploymentGroupsListIgnoredPage(t *testing.T) {
	testCases := map[string]types.Int64{
		"max_items omitted": types.Int64Null(),
		"max_items 10":      types.Int64Value(10),
	}
	for name, maxItems := range testCases {
		t.Run(name, func(t *testing.T) {
			got, requests := readDeploymentGroupsList(t, func(w http.ResponseWriter, _ *http.Request) {
				fmt.Fprint(w, reporterDeploymentGroupsResponse)
			}, maxItems)

			names := resultNames(t, got)
			if want := "tf-test-ci-ring1,tf-test-ci-ring0"; strings.Join(names, ",") != want {
				t.Errorf("names = %v, want [%s]", names, want)
			}
			if requests != 1 {
				t.Errorf("requests = %d, want 1", requests)
			}
		})
	}
}

// A full page is read once. The data source does not ask for page 2.
func TestZeroTrustDeviceDeploymentGroupsListFullPage(t *testing.T) {
	got, requests := readDeploymentGroupsList(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, deploymentGroupsResponse(1, 50, 0, 50, 50))
	}, types.Int64Null())

	if names := resultNames(t, got); len(names) != 50 {
		t.Errorf("result count = %d, want 50", len(names))
	}
	if requests != 1 {
		t.Errorf("requests = %d, want 1", requests)
	}
}

// max_items still caps the result.
func TestZeroTrustDeviceDeploymentGroupsListMaxItems(t *testing.T) {
	got, requests := readDeploymentGroupsList(t, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, reporterDeploymentGroupsResponse)
	}, types.Int64Value(1))

	if names := resultNames(t, got); strings.Join(names, ",") != "tf-test-ci-ring1" {
		t.Errorf("names = %v, want [tf-test-ci-ring1]", names)
	}
	if requests != 1 {
		t.Errorf("requests = %d, want 1", requests)
	}
}
