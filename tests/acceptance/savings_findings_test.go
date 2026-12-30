package acceptance

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// A new workspace has no connection to generate savings findings and nobody has written one, so the read is
// checked for its contract: the API takes every filter and answers an empty queue.
func TestAccSavingsFindings_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceFixture(rName) + `
data "costnative_savings_findings" "all" {
  workspace_id = costnative_workspace.fixture.id
}

data "costnative_savings_findings" "filtered" {
  workspace_id       = costnative_workspace.fixture.id
  stages             = ["toReview"]
  sources            = ["awsCostOptimizationHub", "azureAdvisor"]
  types              = ["rightsizing"]
  min_monthly_saving = "100"
  account_ids        = ["111122223333"]
  regions            = ["eu-central-1"]
  found_within_days  = 30
  without_owner      = true
  efforts            = ["low", "medium"]
  sort               = "largestSaving"
}

data "costnative_savings_findings" "assigned" {
  workspace_id = costnative_workspace.fixture.id
  owner_name   = "Platform team"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.costnative_savings_findings.all", "savings_findings.#", "0"),
					resource.TestCheckResourceAttr("data.costnative_savings_findings.filtered", "savings_findings.#", "0"),
					resource.TestCheckResourceAttr("data.costnative_savings_findings.assigned", "savings_findings.#", "0"),
				),
			},
		},
	})
}

// The seeded sample organization holds two Cost Optimization Hub savings findings on its AWS connection, an
// EC2 rightsize and a Compute Savings Plan, a test machine to stop at night, an Advisor savings plan on
// its Azure one, and no Recommender savings finding, since it has no GCP connection. Their titles and amounts are fixed, so the filters and the sort are checked by them.
func TestAccSavingsFindings_readTheSeededFindings(t *testing.T) {
	testAccUseSampleKey(t)
	rightsize := map[string]string{
		"source":                   "awsCostOptimizationHub",
		"type":                     "rightsizing",
		"title":                    "Rightsize EC2 instance i-0a7c3e91f42b6d805 (m5.large to t3.medium)",
		"estimated_monthly_saving": "48.94000000",
		"currency":                 "EUR",
		"region":                   "eu-central-1",
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccSampleWorkspace + `
data "costnative_savings_findings" "all" {
  workspace_id = data.costnative_workspace.sample.id
}

data "costnative_savings_findings" "rightsizing" {
  workspace_id = data.costnative_workspace.sample.id
  types        = ["rightsizing"]
}

data "costnative_savings_findings" "large" {
  workspace_id       = data.costnative_workspace.sample.id
  min_monthly_saving = "100"
}

data "costnative_savings_findings" "largest_first" {
  workspace_id = data.costnative_workspace.sample.id
  sort         = "largestSaving"
}

data "costnative_savings_findings" "region" {
  workspace_id = data.costnative_workspace.sample.id
  regions      = ["EU-Central-1"]
}

data "costnative_savings_findings" "account" {
  workspace_id = data.costnative_workspace.sample.id
  account_ids  = [data.costnative_savings_findings.rightsizing.savings_findings[0].account_id]
}

data "costnative_savings_findings" "other_account" {
  workspace_id = data.costnative_workspace.sample.id
  account_ids  = ["no-such-account"]
}

data "costnative_savings_findings" "gcp" {
  workspace_id = data.costnative_workspace.sample.id
  sources      = ["gcpRecommender"]
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_savings_findings.all", "savings_findings.#", "4"),
				resource.TestCheckTypeSetElemNestedAttrs("data.costnative_savings_findings.all", "savings_findings.*", rightsize),

				resource.TestCheckResourceAttr("data.costnative_savings_findings.rightsizing", "savings_findings.#", "1"),
				resource.TestCheckTypeSetElemNestedAttrs("data.costnative_savings_findings.rightsizing", "savings_findings.*", rightsize),

				resource.TestCheckResourceAttr("data.costnative_savings_findings.large", "savings_findings.#", "2"),
				resource.TestCheckTypeSetElemNestedAttrs("data.costnative_savings_findings.large", "savings_findings.*", map[string]string{
					"source": "awsCostOptimizationHub", "type": "commitmentPurchase", "estimated_monthly_saving": "339.90000000",
				}),
				resource.TestCheckTypeSetElemNestedAttrs("data.costnative_savings_findings.large", "savings_findings.*", map[string]string{
					"source": "azureAdvisor", "type": "commitmentPurchase", "estimated_monthly_saving": "234.00000000",
				}),

				resource.TestCheckResourceAttr("data.costnative_savings_findings.largest_first", "savings_findings.#", "4"),
				resource.TestCheckResourceAttr("data.costnative_savings_findings.largest_first", "savings_findings.0.type", "commitmentPurchase"),
				resource.TestCheckResourceAttr("data.costnative_savings_findings.largest_first", "savings_findings.1.source", "azureAdvisor"),
				resource.TestCheckResourceAttr("data.costnative_savings_findings.largest_first", "savings_findings.1.estimated_monthly_saving", "234.00000000"),
				resource.TestCheckResourceAttr("data.costnative_savings_findings.largest_first", "savings_findings.2.type", "rightsizing"),
				resource.TestCheckResourceAttr("data.costnative_savings_findings.largest_first", "savings_findings.3.estimated_monthly_saving", "24.60000000"),

				// No commitment names a region, and the three AWS savings findings name the connection's account.
				resource.TestCheckResourceAttr("data.costnative_savings_findings.region", "savings_findings.#", "2"),
				resource.TestCheckTypeSetElemNestedAttrs("data.costnative_savings_findings.region", "savings_findings.*", rightsize),
				resource.TestCheckResourceAttr("data.costnative_savings_findings.account", "savings_findings.#", "3"),
				resource.TestCheckResourceAttr("data.costnative_savings_findings.other_account", "savings_findings.#", "0"),

				resource.TestCheckResourceAttr("data.costnative_savings_findings.gcp", "savings_findings.#", "0"),
			),
		}},
	})
}
