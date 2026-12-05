package load_balancer_pool_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
)

// The mock types below copy the JSON tags of the Load Balancing API's pool
// serializer (cloudflare/ctm/topology, topology/pool.go, origin.go,
// loadshedding.go). Port and the load shedding percents are omitempty, so the
// API never returns a 0 for them.
type zeroValuesAPIOrigin struct {
	Name             string              `json:"name"`
	Address          string              `json:"address"`
	Enabled          *bool               `json:"enabled"`
	Weight           *float64            `json:"weight"`
	DisabledAt       *string             `json:"disabled_at,omitempty"`
	Header           map[string][]string `json:"header,omitempty"`
	VirtualNetworkID *string             `json:"virtual_network_id,omitempty"`
	Port             uint16              `json:"port,omitempty"`
	FlattenCNAME     *bool               `json:"flatten_cname"`
}

type zeroValuesAPILoadShedding struct {
	DefaultPercent float32 `json:"default_percent,omitempty"`
	DefaultPolicy  string  `json:"default_policy,omitempty"`
	SessionPercent float32 `json:"session_percent,omitempty"`
	SessionPolicy  string  `json:"session_policy,omitempty"`
}

type zeroValuesAPIPool struct {
	Description    string                     `json:"description"`
	CreatedOn      string                     `json:"created_on"`
	ModifiedOn     string                     `json:"modified_on"`
	ID             string                     `json:"id"`
	Enabled        bool                       `json:"enabled"`
	MinimumOrigins int                        `json:"minimum_origins"`
	Monitor        *string                    `json:"monitor,omitempty"`
	Name           string                     `json:"name"`
	Email          string                     `json:"notification_email"`
	CheckRegions   []string                   `json:"check_regions"`
	Latitude       *float32                   `json:"latitude,omitempty"`
	Longitude      *float32                   `json:"longitude,omitempty"`
	LoadShedding   *zeroValuesAPILoadShedding `json:"load_shedding,omitempty"`
	OriginSteering *struct {
		Policy string `json:"policy,omitempty"`
	} `json:"origin_steering,omitempty"`
	DisabledAt    *string               `json:"disabled_at,omitempty"`
	Origins       []zeroValuesAPIOrigin `json:"origins"`
	Networks      []string              `json:"networks,omitempty"`
	HealthSources []string              `json:"health_sources,omitempty"`
}

func newZeroValuesPoolServer(t *testing.T, accountID string) *httptest.Server {
	t.Helper()
	const poolID = "17b5962d775c646f3f9725cbc7a53df4"
	collection := "/accounts/" + accountID + "/load_balancers/pools"
	item := collection + "/" + poolID

	var mu sync.Mutex
	var pool *zeroValuesAPIPool
	created := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	writes := 0

	store := func(r *http.Request) error {
		var p zeroValuesAPIPool
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			return err
		}
		yes, one := true, 1.0
		for i := range p.Origins {
			if p.Origins[i].Enabled == nil {
				p.Origins[i].Enabled = &yes
			}
			if p.Origins[i].FlattenCNAME == nil {
				p.Origins[i].FlattenCNAME = &yes
			}
			if p.Origins[i].Weight == nil {
				p.Origins[i].Weight = &one
			}
		}
		sort.SliceStable(p.Origins, func(i, j int) bool { return p.Origins[i].Name < p.Origins[j].Name })
		writes++
		p.ID = poolID
		p.CreatedOn = created.Format(time.RFC3339Nano)
		p.ModifiedOn = created.Add(time.Duration(writes) * time.Minute).Format(time.RFC3339Nano)
		p.Networks = []string{"cloudflare"}
		pool = &p
		return nil
	}

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodPost && r.URL.Path == collection,
			r.Method == http.MethodPut && r.URL.Path == item && pool != nil:
			if err := store(r); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"success":false,"errors":[{"code":1000,"message":%q}],"messages":[],"result":null}`, err.Error())
				return
			}
		case r.Method == http.MethodGet && r.URL.Path == item && pool != nil:
		case r.Method == http.MethodDelete && r.URL.Path == item && pool != nil:
			pool = nil
			fmt.Fprintf(w, `{"success":true,"errors":[],"messages":[],"result":{"id":%q}}`, poolID)
			return
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"success":false,"errors":[{"code":1003,"message":"Not found"}],"messages":[],"result":null}`)
			return
		}

		body, err := json.Marshal(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": pool})
		if err != nil {
			t.Errorf("marshal pool: %v", err)
		}
		_, _ = w.Write(body)
	}))
}

// TestLoadBalancerPoolZeroValuesNoDrift covers GitHub #7401 and #7329: a pool
// with port = 0 origins and zero load shedding percents must plan clean after
// apply, even though the API omits all three from its responses.
func TestLoadBalancerPoolZeroValuesNoDrift(t *testing.T) {
	accountID := "f037e56e89293a057740de681ac9abbe"
	server := newZeroValuesPoolServer(t, accountID)
	defer server.Close()
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")

	name := "cloudflare_load_balancer_pool.test"
	config := fmt.Sprintf(`
resource "cloudflare_load_balancer_pool" "test" {
  account_id = %q
  name       = "example-pool"
  origins = [
    {
      name    = "custom-port.example.com"
      address = "custom-port.example.com"
      port    = 8443
    },
    {
      name    = "default-port.example.com"
      address = "default-port.example.com"
    },
    {
      name    = "primary-origin.example.com"
      address = "primary-origin.example.com"
      enabled = true
      port    = 0
    },
    {
      name    = "replica-origin.example.com"
      address = "replica-origin.example.com"
      enabled = true
      port    = 0
    },
  ]
  load_shedding = {
    default_percent = 0
    default_policy  = "random"
    session_percent = 0
    session_policy  = "hash"
  }
}
`, accountID)

	checks := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(name, "origins.0.port", "8443"),
		resource.TestCheckResourceAttr(name, "origins.1.port", "0"),
		resource.TestCheckResourceAttr(name, "origins.2.port", "0"),
		resource.TestCheckResourceAttr(name, "origins.3.port", "0"),
		resource.TestCheckResourceAttr(name, "load_shedding.default_percent", "0"),
		resource.TestCheckResourceAttr(name, "load_shedding.session_percent", "0"),
		resource.TestCheckResourceAttr(name, "load_shedding.default_policy", "random"),
		resource.TestCheckResourceAttr(name, "load_shedding.session_policy", "hash"),
	)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Apply, refresh and plan again: the framework fails the step
				// if that plan is not empty.
				Config: config,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(name, plancheck.ResourceActionNoop),
					},
				},
				Check: checks,
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateId:     accountID + "/17b5962d775c646f3f9725cbc7a53df4",
				ImportStateVerify: true,
			},
		},
	})
}
