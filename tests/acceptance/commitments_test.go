package acceptance

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// A new workspace reads no connection, so it holds no commitment, and the read is checked for its
// contract: the API takes every filter and answers an empty list, and a provider it does not know is
// refused rather than answered with an empty one.
func TestAccCommitments_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceFixture(rName) + `
data "costnative_commitments" "unknown" {
  workspace_id  = costnative_workspace.fixture.id
  provider_keys = ["retired"]
}
`,
				ExpectError: regexp.MustCompile(`provider_keys(.|\n)*must be one of`),
			},
			{
				Config: testAccWorkspaceFixture(rName) + `
data "costnative_commitments" "all" {
  workspace_id = costnative_workspace.fixture.id
}

data "costnative_commitments" "filtered" {
  workspace_id    = costnative_workspace.fixture.id
  provider_keys   = ["aws"]
  statuses        = ["expiring"]
  types           = ["savingsPlan"]
  service_names   = ["Amazon EC2", "Amazon RDS"]
  account_ids     = ["123456789012"]
  regions         = ["eu-central-1", "eu-west-1"]
  term_years      = 3
  payment_options = ["noUpfront"]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.costnative_commitments.all", "commitments.#", "0"),
					resource.TestCheckResourceAttr("data.costnative_commitments.filtered", "commitments.#", "0"),
					resource.TestCheckResourceAttr("data.costnative_commitments.all", "unread_connections.#", "0"),
				),
			},
		},
	})
}

// The seeded sample organization holds two commitments bought All Upfront on its AWS connection, whose
// terms and statuses are drawn at random and so are not checked, and the consumption commitment of its
// Azure agreement, which has no payment option.
func TestAccCommitments_readTheSeededCommitments(t *testing.T) {
	testAccUseSampleKey(t)
	every := map[string]func(string) error{
		"provider_key":    testAccEquals("aws"),
		"connection_name": testAccEquals(testAccSampleConnection),
		"payment_option":  testAccEquals("allUpfront"),
		"full_term_cost":  testAccNotEmpty,
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccSampleWorkspace + `
data "costnative_commitments" "all" {
  workspace_id = data.costnative_workspace.sample.id
}

data "costnative_commitments" "aws" {
  workspace_id  = data.costnative_workspace.sample.id
  provider_keys = ["aws"]
}

data "costnative_commitments" "consumption" {
  workspace_id = data.costnative_workspace.sample.id
  types        = ["consumptionCommitment"]
}

data "costnative_commitments" "no_upfront" {
  workspace_id    = data.costnative_workspace.sample.id
  payment_options = ["noUpfront"]
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_commitments.all", "commitments.#", "3"),
				resource.TestCheckResourceAttr("data.costnative_commitments.aws", "commitments.#", "2"),
				testAccCheckEveryElem("data.costnative_commitments.aws", "commitments", 2, every),
				resource.TestCheckResourceAttr("data.costnative_commitments.consumption", "commitments.#", "1"),
				resource.TestCheckResourceAttr("data.costnative_commitments.consumption", "commitments.0.provider_key", "azure"),
				resource.TestCheckResourceAttr("data.costnative_commitments.consumption", "commitments.0.connection_name", testAccSampleAgreement),
				resource.TestCheckNoResourceAttr("data.costnative_commitments.consumption", "commitments.0.payment_option"),
				resource.TestCheckResourceAttr("data.costnative_commitments.no_upfront", "commitments.#", "0"),
			),
		}},
	})
}
