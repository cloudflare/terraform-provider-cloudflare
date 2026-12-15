package r2_bucket_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/r2"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	forceDestroyAccountID = "0123456789abcdef0123456789abcdef"
	forceDestroyBucket    = "force-destroy-test"
	forceDestroyJobID     = "7f24658b-31d7-4b91-9a12-cb5a2c99b294"
	forceDestroyResource  = "cloudflare_r2_bucket.test"
)

// fakeR2 mimics the R2 bucket, bucket job and object list endpoints the
// resource calls. A prefix-delete job runs once: creating it returns RUNNING
// and the first poll deletes every unlocked object and returns COMPLETED. The
// bucket can't be deleted while it has objects, as in the R2 API.
type fakeR2 struct {
	t  *testing.T
	mu sync.Mutex

	bucketExists bool
	objects      map[string]bool
	// lockedKeys survive a prefix-delete job.
	lockedKeys map[string]bool

	bucketBodies  []string
	jobBodies     []string
	jurisdictions []string
	jobPolls      int
	objectLists   int
	bucketDeletes int
	patches       int
}

func newFakeR2(t *testing.T) *fakeR2 {
	t.Helper()
	api := &fakeR2{t: t, objects: map[string]bool{}, lockedKeys: map[string]bool{}}
	server := httptest.NewServer(http.HandlerFunc(api.serveHTTP))
	t.Cleanup(server.Close)
	t.Setenv("CLOUDFLARE_BASE_URL", server.URL)
	t.Setenv("CLOUDFLARE_API_TOKEN", strings.Repeat("x", 40))
	t.Setenv("CLOUDFLARE_API_KEY", "")
	t.Setenv("CLOUDFLARE_EMAIL", "")
	return api
}

func (a *fakeR2) addObjects(keys ...string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, key := range keys {
		a.objects[key] = true
	}
}

func (a *fakeR2) lock(keys ...string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, key := range keys {
		a.lockedKeys[key] = true
	}
}

func (a *fakeR2) objectCount() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.objects)
}

func (a *fakeR2) serveHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.jurisdictions = append(a.jurisdictions, r.Header.Get("cf-r2-jurisdiction"))

	bucketsPath := "/accounts/" + forceDestroyAccountID + "/r2/buckets"
	bucketPath := bucketsPath + "/" + forceDestroyBucket
	jobsPath := bucketPath + "/jobs"
	objectsPath := bucketPath + "/objects"
	rawPath := r.URL.EscapedPath()

	switch {
	case rawPath == bucketsPath && r.Method == http.MethodPost:
		body, _ := io.ReadAll(r.Body)
		a.bucketBodies = append(a.bucketBodies, string(body))
		a.bucketExists = true
		writeR2Result(w, a.bucket())
	case rawPath == bucketPath:
		if !a.bucketExists {
			writeR2Error(w, http.StatusNotFound, 10006, "The specified bucket does not exist.")
			return
		}
		switch r.Method {
		case http.MethodGet:
			writeR2Result(w, a.bucket())
		case http.MethodPatch:
			a.patches++
			body, _ := io.ReadAll(r.Body)
			a.bucketBodies = append(a.bucketBodies, string(body))
			writeR2Result(w, a.bucket())
		case http.MethodDelete:
			a.bucketDeletes++
			if len(a.objects) > 0 {
				writeR2Error(w, http.StatusConflict, 10008, "The bucket you tried to delete is not empty.")
				return
			}
			a.bucketExists = false
			writeR2Result(w, map[string]any{})
		default:
			http.Error(w, "unexpected method "+r.Method, http.StatusMethodNotAllowed)
		}
	case rawPath == jobsPath && r.Method == http.MethodPost:
		body, _ := io.ReadAll(r.Body)
		a.jobBodies = append(a.jobBodies, string(body))
		writeR2Result(w, forceDestroyJob("RUNNING", 0))
	case rawPath == jobsPath+"/"+forceDestroyJobID && r.Method == http.MethodGet:
		a.jobPolls++
		deleted := 0
		for key := range a.objects {
			if !a.lockedKeys[key] {
				delete(a.objects, key)
				deleted++
			}
		}
		writeR2Result(w, forceDestroyJob("COMPLETED", deleted))
	case rawPath == objectsPath && r.Method == http.MethodGet:
		a.objectLists++
		result := make([]map[string]any, 0, len(a.objects))
		for key := range a.objects {
			result = append(result, map[string]any{"key": key, "size": 1, "etag": "e", "last_modified": "2026-01-01T00:00:00Z"})
		}
		writeR2Result(w, result)
	default:
		a.t.Errorf("unexpected request %s %s", r.Method, rawPath)
		http.Error(w, "unexpected request", http.StatusNotFound)
	}
}

func (a *fakeR2) bucket() map[string]any {
	return map[string]any{
		"name":          forceDestroyBucket,
		"creation_date": "2026-01-01T00:00:00Z",
		"location":      "ENAM",
		"storage_class": "Standard",
		"jurisdiction":  "eu",
	}
}

func forceDestroyJob(status string, deleted int) map[string]any {
	return map[string]any{
		"id":           forceDestroyJobID,
		"jobType":      "prefixDelete",
		"status":       status,
		"startTime":    "2026-01-01T00:00:00Z",
		"prefixDelete": map[string]any{"prefix": "", "deletedObjects": deleted, "isBucketClear": true},
	}
}

func writeR2Result(w http.ResponseWriter, result any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "errors": []any{}, "messages": []any{}, "result": result})
}

func writeR2Error(w http.ResponseWriter, status int, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success":  false,
		"errors":   []any{map[string]any{"code": code, "message": message}},
		"messages": []any{},
		"result":   nil,
	})
}

func forceDestroyConfig(forceDestroy string) string {
	attr := ""
	if forceDestroy != "" {
		attr = "\n  force_destroy = " + forceDestroy
	}
	return fmt.Sprintf(`
resource "cloudflare_r2_bucket" "test" {
  account_id   = %q
  name         = %q
  jurisdiction = "eu"%s
}
`, forceDestroyAccountID, forceDestroyBucket, attr)
}

// TestR2BucketForceDestroy checks that destroying a non-empty bucket fails
// without force_destroy, and that with it the provider empties the bucket
// with one prefix-delete job in the bucket's jurisdiction before deleting it.
func TestR2BucketForceDestroy(t *testing.T) {
	api := newFakeR2(t)
	objects := []string{"a.txt", "b.txt", "logs/2026/01.json", "logs/2026/02 copy.json", "z?#%.bin", "a/../b"}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			api.mu.Lock()
			defer api.mu.Unlock()
			if api.bucketExists {
				return fmt.Errorf("bucket still exists")
			}
			if len(api.objects) != 0 {
				return fmt.Errorf("objects left after force_destroy: %v", api.objects)
			}
			if len(api.jobBodies) != 1 {
				return fmt.Errorf("created %d prefix-delete jobs, want 1", len(api.jobBodies))
			}
			var body map[string]any
			if err := json.Unmarshal([]byte(api.jobBodies[0]), &body); err != nil {
				return err
			}
			if body["jobType"] != "prefixDelete" || body["prefix"] != "" {
				return fmt.Errorf("job body = %s, want a prefixDelete job with an empty prefix", api.jobBodies[0])
			}
			if api.jobPolls != 1 || api.objectLists != 1 {
				return fmt.Errorf("job polls = %d, object lists = %d, want 1 and 1", api.jobPolls, api.objectLists)
			}
			for i, j := range api.jurisdictions {
				if j != "eu" {
					return fmt.Errorf("request %d sent jurisdiction %q, want eu", i, j)
				}
			}
			for _, body := range api.bucketBodies {
				if strings.Contains(body, "force_destroy") {
					return fmt.Errorf("force_destroy was sent to the API: %s", body)
				}
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: forceDestroyConfig(""),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(forceDestroyResource, tfjsonpath.New("force_destroy"), knownvalue.Null()),
				},
			},
			{
				// Without force_destroy, a non-empty bucket fails to delete as before.
				PreConfig:   func() { api.addObjects(objects...) },
				Config:      forceDestroyConfig(""),
				Destroy:     true,
				ExpectError: regexp.MustCompile(`not empty`),
			},
			{
				PreConfig: func() {
					if n := api.objectCount(); n != len(objects) {
						t.Fatalf("objects deleted without force_destroy: %d of %d remain", n, len(objects))
					}
					api.mu.Lock()
					defer api.mu.Unlock()
					if len(api.jobBodies) != 0 || api.objectLists != 0 {
						t.Fatalf("the bucket was emptied or listed without force_destroy")
					}
				},
				// Turning on force_destroy changes nothing in the API, so no PATCH is sent.
				Check: func(*terraform.State) error {
					api.mu.Lock()
					defer api.mu.Unlock()
					if api.patches != 0 {
						return fmt.Errorf("changing only force_destroy sent %d PATCH requests, want 0", api.patches)
					}
					return nil
				},
				Config: forceDestroyConfig("true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(forceDestroyResource, plancheck.ResourceActionUpdate)},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(forceDestroyResource, tfjsonpath.New("force_destroy"), knownvalue.Bool(true)),
				},
			},
			{
				// An imported bucket has force_destroy null, which means off.
				ResourceName:            forceDestroyResource,
				ImportState:             true,
				ImportStateId:           forceDestroyAccountID + "/" + forceDestroyBucket + "/eu",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"force_destroy"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if v, ok := states[0].Attributes["force_destroy"]; ok && v != "" {
						return fmt.Errorf("imported force_destroy = %q, want null", v)
					}
					return nil
				},
			},
			{
				// force_destroy survives a refresh, which reads the bucket from the API.
				Config: forceDestroyConfig("true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(forceDestroyResource, tfjsonpath.New("force_destroy"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

// TestR2BucketForceDestroyStopsWhenObjectsRemain checks that objects left
// after the job, such as locked ones, fail the destroy with an error naming
// them, and the bucket isn't deleted.
func TestR2BucketForceDestroyStopsWhenObjectsRemain(t *testing.T) {
	api := newFakeR2(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: forceDestroyConfig("true"),
			},
			{
				PreConfig: func() {
					api.addObjects("a-locked", "b", "c")
					api.lock("a-locked")
				},
				Config:      forceDestroyConfig("true"),
				Destroy:     true,
				ExpectError: regexp.MustCompile(`(?s)objects remain in the bucket.*"a-locked"`),
			},
			{
				PreConfig: func() {
					api.mu.Lock()
					defer api.mu.Unlock()
					if api.bucketDeletes != 0 {
						t.Errorf("bucket delete called %d times with objects left, want 0", api.bucketDeletes)
					}
					if !api.bucketExists || len(api.objects) != 1 || !api.objects["a-locked"] {
						t.Errorf("bucket=%v objects=%v, want the bucket with only the locked object", api.bucketExists, api.objects)
					}
					api.lockedKeys = map[string]bool{}
				},
				Config: forceDestroyConfig("true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

// TestAccCloudflareR2Bucket_ForceDestroy fills a live bucket with objects,
// including keys with reserved characters, and checks that destroying it with
// force_destroy deletes them and the bucket. The R2 object endpoints don't
// decode "%23" or "%25" in a key, so the last key is stored as "q?%23%25.bin"
// and can't be deleted through its object path; the prefix-delete job still
// deletes it.
func TestAccCloudflareR2Bucket_ForceDestroy(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	resourceName := "cloudflare_r2_bucket." + rnd
	config := fmt.Sprintf(`
resource "cloudflare_r2_bucket" "%[1]s" {
  account_id    = %[2]q
  name          = %[1]q
  force_destroy = true
}
`, rnd, accountID)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflareR2BucketDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(resourceName, tfjsonpath.New("force_destroy"), knownvalue.Bool(true)),
				},
				Check: func(*terraform.State) error {
					client := acctest.SharedClient()
					for _, key := range []string{"a.txt", "dir/with space.txt", "q?#%.bin"} {
						segments := strings.Split(key, "/")
						for i, segment := range segments {
							segments[i] = url.PathEscape(segment)
						}
						_, err := client.R2.Buckets.Objects.Upload(
							context.Background(),
							rnd,
							strings.Join(segments, "/"),
							strings.NewReader("force_destroy test"),
							r2.BucketObjectUploadParams{AccountID: cloudflare.F(accountID)},
						)
						if err != nil {
							return fmt.Errorf("failed to upload %q: %w", key, err)
						}
					}
					return nil
				},
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
