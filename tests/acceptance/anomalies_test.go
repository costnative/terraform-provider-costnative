package acceptance

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The seeded sample organization's AWS connection, which bills, its Kubernetes staging cluster,
// which reports but bills nothing, and the Azure connection whose agreement holds its consumption
// commitment.
const (
	testAccSampleConnection     = "AWS E2E Company"
	testAccSampleIdleConnection = "Staging EU"
	testAccSampleAgreement      = "E2E Azure agreement"
)

// The acceptance organization has no anomalies to rely on, since detection needs a month of real
// cost, so the read is checked for its contract: it answers with a list, and naming a connection
// the organization does not have is an error rather than every connection.
func TestAccAnomalies_basic(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `data "costnative_anomalies" "open" { statuses = ["open"] }`,
				Check:  resource.TestCheckResourceAttrSet("data.costnative_anomalies.open", "anomalies.#"),
			},
			{
				Config:      `data "costnative_anomalies" "unknown" { connection_ids = ["prv_AAAAAAAAAAAAAAAAAAAAAA"] }`,
				ExpectError: regexp.MustCompile(`(?i)not found|404`),
			},
		},
	})
}

// The seeded sample organization's AWS connection bills, so it holds anomalies; its Kubernetes
// staging cluster reports but bills nothing, so it holds none. Which anomalies are open, and their
// figures, are drawn at random, so they are checked set, never valued.
func TestAccAnomalies_readTheSeededAnomalies(t *testing.T) {
	testAccUseSampleKey(t)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
data "costnative_connection" "aws" {
  name = %q
}

data "costnative_connection" "idle" {
  name = %q
}

data "costnative_anomalies" "aws" {
  connection_ids = [data.costnative_connection.aws.id]
}

data "costnative_anomalies" "open" {
  statuses = ["open"]
}

data "costnative_anomalies" "idle" {
  connection_ids = [data.costnative_connection.idle.id]
}
`, testAccSampleConnection, testAccSampleIdleConnection),
			Check: resource.ComposeAggregateTestCheckFunc(
				func(s *terraform.State) error {
					aws, ok := s.RootModule().Resources["data.costnative_connection.aws"]
					if !ok {
						return fmt.Errorf("data.costnative_connection.aws not in state")
					}
					return testAccCheckEveryElem("data.costnative_anomalies.aws", "anomalies", 1, map[string]func(string) error{
						"connection_id": testAccEquals(aws.Primary.ID),
						"service_name":  testAccNotEmpty,
						"actual_cost":   testAccNotEmpty,
						"expected_cost": testAccNotEmpty,
					})(s)
				},
				testAccCheckEveryElem("data.costnative_anomalies.open", "anomalies", 1, map[string]func(string) error{
					"status": testAccEquals("open"),
				}),
				resource.TestCheckResourceAttr("data.costnative_anomalies.idle", "anomalies.#", "0"),
			),
		}},
	})
}
