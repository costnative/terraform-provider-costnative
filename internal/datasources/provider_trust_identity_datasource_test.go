package datasources_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The outputs carry no sensitive mark: Terraform refuses an output of a sensitive value without one, and a mark on the
// external ID would hide the whole trust policy it stands in from every plan.
func TestProviderTrustIdentityDataSourceReadsWhatAnAccountTrusts(t *testing.T) {
	t.Parallel()
	const template = "https://costnative-cloudformation.s3.eu-central-1.amazonaws.com/costnative-aws-v2.json"
	const identity = "data.costnative_provider_trust_identity.this"
	for name, tc := range map[string]struct {
		key    string
		answer map[string]any
		set    map[string]string
		null   []string
	}{
		"aws": {
			"aws",
			map[string]any{"provider": "aws", "principalArn": "arn:aws:iam::111122223333:role/costnative-connector",
				"externalId": "cf-ext-0001", "templateUrl": template, "region": "eu-central-1"},
			map[string]string{"principal_arn": "arn:aws:iam::111122223333:role/costnative-connector",
				"external_id": "cf-ext-0001", "template_url": template, "region": "eu-central-1"},
			[]string{"issuer", "subject", "audience", "service_account_email", "google_organization_id", "directory_customer_id"},
		},
		"aws without a template": {
			"aws",
			map[string]any{"provider": "aws", "principalArn": "arn:aws:iam::111122223333:role/costnative-connector",
				"externalId": "cf-ext-0001", "region": "eu-central-1"},
			map[string]string{"external_id": "cf-ext-0001"},
			[]string{"template_url"},
		},
		"azure": {
			"azure",
			map[string]any{"provider": "azure", "issuer": "https://accounts.google.com", "subject": "104729000000000001",
				"audience": "api://AzureADTokenExchange"},
			map[string]string{"issuer": "https://accounts.google.com", "subject": "104729000000000001",
				"audience": "api://AzureADTokenExchange"},
			[]string{"principal_arn", "external_id", "service_account_email"},
		},
		"gcp": {
			"gcp",
			map[string]any{"provider": "gcp", "serviceAccountEmail": "org-aaaaaaaaaaaaaaaaaaaaaaaaaa@costnative-prod-connect.iam.gserviceaccount.com",
				"googleOrganizationId": "123456789012", "directoryCustomerId": "C01234567"},
			map[string]string{"service_account_email": "org-aaaaaaaaaaaaaaaaaaaaaaaaaa@costnative-prod-connect.iam.gserviceaccount.com",
				"google_organization_id": "123456789012", "directory_customer_id": "C01234567"},
			[]string{"principal_arn", "subject"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("GET /v1/providers/"+tc.key+"/trust-identity", func(fakeapi.Request) fakeapi.Response { return fakeapi.JSON(tc.answer) })
			checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr(identity, "provider_key", tc.key)}
			for attribute, value := range tc.set {
				checks = append(checks, resource.TestCheckResourceAttr(identity, attribute, value))
			}
			for _, attribute := range tc.null {
				checks = append(checks, resource.TestCheckNoResourceAttr(identity, attribute))
			}

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + `
data "costnative_provider_trust_identity" "this" {
  provider_key = "` + tc.key + `"
}

output "external_id" {
  value = data.costnative_provider_trust_identity.this.external_id
}
`,
					Check: resource.ComposeAggregateTestCheckFunc(checks...),
				}},
			})
		})
	}
}

func TestProviderTrustIdentityDataSourceSaysWhatCreatesAMissingOne(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		code string
		want string
	}{
		"not created yet": {"not_provisioned", `Not created yet(.|\n)*costnative_provider_trust_identity`},
		"none to create":  {"no_trust_identity", `Failed to read the trust identity`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("GET /v1/providers/{provider}/trust-identity", func(fakeapi.Request) fakeapi.Response {
				missing := fakeapi.NotFound()
				missing.Body.(map[string]any)["errors"] = []any{map[string]any{"code": tc.code, "message": "No identity"}}
				return missing
			})
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + `data "costnative_provider_trust_identity" "this" { provider_key = "gcp" }`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}

func TestProviderTrustIdentityDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/providers/{provider}/trust-identity", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusForbidden, "forbidden", "token lacks manageConnections")
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock() + `data "costnative_provider_trust_identity" "this" { provider_key = "aws" }`,
			ExpectError: regexp.MustCompile(`Failed to read the trust identity(.|\n)*token lacks manageConnections`),
		}},
	})
}
