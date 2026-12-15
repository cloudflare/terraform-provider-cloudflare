package pages_domain_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/cloudflare/terraform-provider-cloudflare/internal/acctest"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/pages"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/cfsdk/zones"
	"github.com/cloudflare/terraform-provider-cloudflare/internal/utils"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestMain(m *testing.M) {
	resource.TestMain(m)
}

func init() {
	resource.AddTestSweepers("cloudflare_pages_domain", &resource.Sweeper{
		Name: "cloudflare_pages_domain",
		F:    testSweepCloudflarePagesDomains,
	})
}

func testSweepCloudflarePagesDomains(r string) error {
	ctx := context.Background()
	client := acctest.SharedClient()

	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	if accountID == "" {
		tflog.Info(ctx, "Skipping pages domains sweep: CLOUDFLARE_ACCOUNT_ID not set")
		return nil
	}

	// List all pages projects
	projectsPage, err := client.Pages.Projects.List(ctx, pages.ProjectListParams{
		AccountID: cloudflare.F(accountID),
	})
	if err != nil {
		tflog.Error(ctx, fmt.Sprintf("Failed to fetch pages projects: %s", err))
		return fmt.Errorf("failed to fetch pages projects: %w", err)
	}

	if len(projectsPage.Result) == 0 {
		tflog.Info(ctx, "No pages projects found, skipping pages domains sweep")
		return nil
	}

	// For each project, list and delete its domains
	for _, project := range projectsPage.Result {
		// Only process projects that would be swept themselves
		if !utils.ShouldSweepResource(project.Name) {
			continue
		}

		domainsPage, err := client.Pages.Projects.Domains.List(ctx, project.Name, pages.ProjectDomainListParams{
			AccountID: cloudflare.F(accountID),
		})
		if err != nil {
			tflog.Error(ctx, fmt.Sprintf("Failed to fetch domains for pages project %s: %s", project.Name, err))
			continue
		}

		for _, domain := range domainsPage.Result {
			tflog.Info(ctx, fmt.Sprintf("Deleting pages domain: %s (project: %s, account: %s)", domain.Name, project.Name, accountID))
			_, err := client.Pages.Projects.Domains.Delete(ctx, project.Name, domain.Name, pages.ProjectDomainDeleteParams{
				AccountID: cloudflare.F(accountID),
			})
			if err != nil {
				tflog.Error(ctx, fmt.Sprintf("Failed to delete pages domain %s: %s", domain.Name, err))
				continue
			}
			tflog.Info(ctx, fmt.Sprintf("Deleted pages domain: %s", domain.Name))
		}
	}

	return nil
}

func TestAccCloudflarePagesDomain(t *testing.T) {
	t.Parallel()

	rnd := utils.GenerateRandomResourceName()
	name := "cloudflare_pages_domain." + rnd
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")

	client := acctest.SharedClient()
	zonePage, err := client.Zones.List(context.Background(), zones.ZoneListParams{
		Account: cloudflare.F(zones.ZoneListParamsAccount{
			ID: cloudflare.F(accountID),
		}),
	})
	if err != nil || zonePage == nil || len(zonePage.Result) == 0 {
		t.Skip("No zones available in account for testing")
	}

	domain := zonePage.Result[0].Name
	fullDomain := rnd + "." + domain

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckCloudflarePagesDomainDestroy,
		Steps: []resource.TestStep{
			{
				Config: acctest.LoadTestCase("pagesdomainconfig.tf", rnd, accountID, rnd, fullDomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(name, tfjsonpath.New("account_id"), knownvalue.StringExact(accountID)),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("project_name"), knownvalue.StringExact(rnd)),
					statecheck.ExpectKnownValue(name, tfjsonpath.New("name"), knownvalue.StringExact(fullDomain)),
				},
				Check: testAccCheckCloudflarePagesDomainExists(name, accountID, rnd, fullDomain),
				//ExpectNonEmptyPlan: true, // Pages project computed fields (canonical_deployment, latest_deployment, etc.) can change
			},
			{
				ResourceName:        name,
				ImportState:         true,
				ImportStateIdPrefix: fmt.Sprintf("%s/%s/", accountID, rnd),
				ImportStateVerify:   true,
				ImportStateVerifyIgnore: []string{
					"status",
					"validation_data",
					"verification_data",
				},
			},
		},
	})
}

func testAccCheckCloudflarePagesDomainDestroy(s *terraform.State) error {
	client := acctest.SharedClient()

	for _, rs := range s.RootModule().Resources {
		if rs.Type == "cloudflare_pages_domain" {
			accountID := rs.Primary.Attributes["account_id"]
			projectName := rs.Primary.Attributes["project_name"]
			domainName := rs.Primary.Attributes["name"]

			_, err := client.Pages.Projects.Domains.Get(
				context.Background(),
				projectName,
				domainName,
				pages.ProjectDomainGetParams{
					AccountID: cloudflare.F(accountID),
				},
			)

			if err == nil {
				return fmt.Errorf("pages domain %s for project %s still exists", domainName, projectName)
			}
		}

		if rs.Type == "cloudflare_pages_project" {
			accountID := rs.Primary.Attributes["account_id"]
			projectName := rs.Primary.Attributes["name"]

			_, err := client.Pages.Projects.Get(
				context.Background(),
				projectName,
				pages.ProjectGetParams{
					AccountID: cloudflare.F(accountID),
				},
			)

			if err == nil {
				return fmt.Errorf("pages project %s still exists", projectName)
			}
		}
	}

	return nil
}

func testAccCheckCloudflarePagesDomainExists(resourceName, accountID, projectName, domainName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("no pages domain ID is set")
		}

		client := acctest.SharedClient()
		_, err := client.Pages.Projects.Domains.Get(
			context.Background(),
			projectName,
			domainName,
			pages.ProjectDomainGetParams{
				AccountID: cloudflare.F(accountID),
			},
		)

		if err != nil {
			return fmt.Errorf("pages domain not found: %s", err)
		}

		return nil
	}
}

func TestAccUpgradePagesDomain_FromPublishedV5(t *testing.T) {
	rnd := utils.GenerateRandomResourceName()
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	client := acctest.SharedClient()
	zonePage, err := client.Zones.List(context.Background(), zones.ZoneListParams{
		Account: cloudflare.F(zones.ZoneListParamsAccount{
			ID: cloudflare.F(accountID),
		}),
	})
	if err != nil || zonePage == nil || len(zonePage.Result) == 0 {
		t.Skip("No zones available in account for testing")
	}
	domain := zonePage.Result[0].Name
	fullDomain := rnd + "." + domain

	config := acctest.LoadTestCase("pagesdomainconfig.tf", rnd, accountID, rnd, fullDomain)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.TestAccPreCheck(t)
			acctest.TestAccPreCheck_AccountID(t)
		},
		Steps: []resource.TestStep{
			{
				// Step 1: Create with v5.16.0 (schema version 0)
				ExternalProviders: map[string]resource.ExternalProvider{
					"cloudflare": {
						Source:            "cloudflare/cloudflare",
						VersionConstraint: "5.16.0",
					},
				},
				Config: config,
			},
			{
				// Step 2: Upgrade to v5.17.0 (stepping stone - schema version 1)
				// This is required because schema version 0 -> 1 state upgrader
				// expects v4 SDKv2 format, but v5.16.0 state is v5 Plugin Framework format
				ExternalProviders: map[string]resource.ExternalProvider{
					"cloudflare": {
						Source:            "cloudflare/cloudflare",
						VersionConstraint: "5.17.0",
					},
				},
				Config: config,
			},
			{
				// Step 3: Upgrade to current provider version
				ProtoV6ProviderFactories: acctest.TestAccProtoV6ProviderFactories,
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}
