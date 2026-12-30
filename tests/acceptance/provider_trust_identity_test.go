package acceptance

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The identity is the organization's, so reading it again names the same one.
func TestAccProviderTrustIdentity_basic(t *testing.T) {
	if os.Getenv("COSTNATIVE_ACC_GCP_PROJECT_ID") == "" {
		t.Skip("COSTNATIVE_ACC_GCP_PROJECT_ID must be set")
	}
	account := regexp.MustCompile(`^(org|loc)-[a-z2-7]{26}@costnative-(dev|prod)-connect\.iam\.gserviceaccount\.com$`)
	for key, check := range map[string]resource.TestCheckFunc{
		"azure": resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("costnative_provider_trust_identity.this", "issuer", "https://accounts.google.com"),
			resource.TestCheckResourceAttr("costnative_provider_trust_identity.this", "audience", "api://AzureADTokenExchange"),
			resource.TestMatchResourceAttr("costnative_provider_trust_identity.this", "subject", regexp.MustCompile(`^[0-9]+$`)),
		),
		"gcp": resource.TestMatchResourceAttr("costnative_provider_trust_identity.this", "service_account_email", account),
	} {
		t.Run(key, func(t *testing.T) {
			config := fmt.Sprintf(`resource "costnative_provider_trust_identity" "this" { provider_key = %q }`, key)
			resource.ParallelTest(t, resource.TestCase{
				PreCheck:                 func() { testAccPreCheck(t) },
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps:                    []resource.TestStep{{Config: config, Check: check}, {Config: config, PlanOnly: true}},
			})
		})
	}
}

// AWS has nothing to create, so its values are there for every organization.
func TestAccProviderTrustIdentityDataSource_aws(t *testing.T) {
	const config = `data "costnative_provider_trust_identity" "this" { provider_key = "aws" }`
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("data.costnative_provider_trust_identity.this", "principal_arn",
						regexp.MustCompile(`^arn:aws:iam::[0-9]{12}:role/costnative-connector-(dev|prod)$`)),
					resource.TestMatchResourceAttr("data.costnative_provider_trust_identity.this", "external_id",
						regexp.MustCompile(`^cf-[0-9a-f]{32}$`)),
					resource.TestCheckResourceAttr("data.costnative_provider_trust_identity.this", "region", "us-east-1"),
				),
			},
			{Config: config, PlanOnly: true},
		},
	})
}

// A GCP connection needs a billing export shared with the organization's service account, which
// only a dataset prepared for this test has; it runs when its three values are set.
func TestAccConnection_gcp(t *testing.T) {
	billingAccount := os.Getenv("COSTNATIVE_ACC_GCP_BILLING_ACCOUNT_ID")
	project := os.Getenv("COSTNATIVE_ACC_GCP_PROJECT_ID")
	dataset := os.Getenv("COSTNATIVE_ACC_GCP_DATASET")
	if billingAccount == "" || project == "" || dataset == "" {
		t.Skip("COSTNATIVE_ACC_GCP_BILLING_ACCOUNT_ID, COSTNATIVE_ACC_GCP_PROJECT_ID and COSTNATIVE_ACC_GCP_DATASET must be set")
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
resource "costnative_provider_trust_identity" "gcp" {
  provider_key = "gcp"
}

resource "costnative_connection" "gcp" {
  deletion_protection = false
  provider_key = "gcp"
  name         = "GCP acceptance"
  credentials = {
    billing_account_id = %q
    project_id         = %q
    billing_dataset    = %q
  }
  depends_on = [costnative_provider_trust_identity.gcp]
}
`, billingAccount, project, dataset),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_connection.gcp", "id"),
					resource.TestCheckResourceAttr("costnative_connection.gcp", "account_id", billingAccount),
				),
			},
		},
	})
}
