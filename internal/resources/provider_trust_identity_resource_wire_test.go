package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"sync/atomic"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	trustIdentity       = "costnative_provider_trust_identity.this"
	trustIdentityPath   = "/v1/providers/{provider}/trust-identity"
	serviceAccountEmail = "org-aaaaaaaaaaaaaaaaaaaaaaaaaa@costnative-prod-connect.iam.gserviceaccount.com"
)

func trustIdentityConfig(api *fakeapi.Server, key string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_provider_trust_identity" "this" {
  provider_key = %q
}
`, key)
}

// missingIdentity is the 404 of an identity that is not there, whose text and code say why.
func missingIdentity(code, why string) fakeapi.Response {
	missing := fakeapi.Problem(http.StatusNotFound, "not_found", why)
	missing.Body.(map[string]any)["errors"] = []any{map[string]any{"code": code, "message": why}}
	return missing
}

func federatedIdentity(key, subject string, email any) map[string]any {
	return map[string]any{
		"provider": key, "issuer": "https://accounts.google.com", "subject": subject, "audience": "audience-of-" + key,
		"serviceAccountEmail": email,
	}
}

// An identity is created once and read on every refresh, one that is gone is created again so that what trusts it is
// applied again, and it is kept on destroy: it belongs to the organization, not to this configuration.
func TestProviderTrustIdentityIsReadOnRefreshCreatedAgainWhenGoneAndKeptOnDestroy(t *testing.T) {
	t.Parallel()
	for key, tc := range map[string]struct {
		answer map[string]any
		set    map[string]string
		null   []string
	}{
		"azure": {
			federatedIdentity("azure", "104729000000000001", nil),
			map[string]string{"issuer": "https://accounts.google.com", "subject": "104729000000000001", "audience": "audience-of-azure"},
			[]string{"service_account_email", "google_organization_id", "directory_customer_id"},
		},
		"gcp": {
			map[string]any{"provider": "gcp", "serviceAccountEmail": serviceAccountEmail, "googleOrganizationId": "123456789012"},
			map[string]string{"service_account_email": serviceAccountEmail, "google_organization_id": "123456789012"},
			[]string{"issuer", "subject", "audience", "directory_customer_id"},
		},
		"anthropic": {
			federatedIdentity("anthropic", "104729000000000002", serviceAccountEmail),
			map[string]string{"subject": "104729000000000002", "service_account_email": serviceAccountEmail},
			[]string{"google_organization_id", "directory_customer_id"},
		},
	} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			var exists atomic.Bool
			api := fakeapi.New(t)
			api.Handle("PUT "+trustIdentityPath, func(fakeapi.Request) fakeapi.Response {
				exists.Store(true)
				return fakeapi.JSON(tc.answer)
			})
			api.Handle("GET "+trustIdentityPath, func(fakeapi.Request) fakeapi.Response {
				if !exists.Load() {
					return missingIdentity("not_provisioned", "The trust identity was not created yet.")
				}
				return fakeapi.JSON(tc.answer)
			})
			created := func(want int) resource.TestCheckFunc {
				return func(*terraform.State) error {
					if sent := len(api.Requests(http.MethodPut, "/v1/providers/"+key+"/trust-identity")); sent != want {
						return fmt.Errorf("the identity was created %d times, want %d", sent, want)
					}
					return nil
				}
			}
			checks := []resource.TestCheckFunc{resource.TestCheckResourceAttr(trustIdentity, "id", key), created(1)}
			for name, value := range tc.set {
				checks = append(checks, resource.TestCheckResourceAttr(trustIdentity, name, value))
			}
			for _, name := range tc.null {
				checks = append(checks, resource.TestCheckNoResourceAttr(trustIdentity, name))
			}

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: trustIdentityConfig(api, key), Check: resource.ComposeAggregateTestCheckFunc(checks...)},
					{RefreshState: true, Check: created(1)},
					{Config: trustIdentityConfig(api, key), PlanOnly: true},
					{
						PreConfig: func() { exists.Store(false) },
						Config:    trustIdentityConfig(api, key),
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(trustIdentity, plancheck.ResourceActionCreate),
						}},
						Check: created(2),
					},
				},
				CheckDestroy: func(*terraform.State) error {
					if rs := api.Requests(http.MethodDelete, ""); len(rs) != 0 {
						return fmt.Errorf("destroy sent %s %s, want no request", rs[0].Method, rs[0].Path)
					}
					return nil
				},
			})
		})
	}
}

// A refresh follows an identity Costnative recreated, which has a new subject, and another provider replaces the
// resource, since it has an identity of its own.
func TestProviderTrustIdentityFollowsANewSubjectAndIsReplacedForAnotherProvider(t *testing.T) {
	t.Parallel()
	var subject atomic.Value
	subject.Store("104729000000000001")
	api := fakeapi.New(t)
	answer := func(r fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(federatedIdentity(r.PathValue("provider"), subject.Load().(string), nil))
	}
	api.Handle("PUT "+trustIdentityPath, answer)
	api.Handle("GET "+trustIdentityPath, answer)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: trustIdentityConfig(api, "azure")},
			{
				PreConfig:    func() { subject.Store("104729000000000099") },
				RefreshState: true,
				Check:        resource.TestCheckResourceAttr(trustIdentity, "subject", "104729000000000099"),
			},
			{
				Config: trustIdentityConfig(api, "anthropic"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(trustIdentity, plancheck.ResourceActionReplace),
				}},
				Check: resource.TestCheckResourceAttr(trustIdentity, "audience", "audience-of-anthropic"),
			},
		},
	})
}

// AWS has nothing to create, and as a resource its values would be unknown to the plan that needs them, so the
// configuration is refused with the data source to use instead.
func TestProviderTrustIdentityOfAWSIsRefusedAtValidate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      trustIdentityConfig(api, "aws"),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`Nothing to create for AWS(.|\n)*data(.|\n)*costnative_provider_trust_identity`),
		}},
	})
	if sent := api.Requests("", "/v1/providers/aws/trust-identity"); len(sent) != 0 {
		t.Errorf("a refused configuration sent %s %s", sent[0].Method, sent[0].Path)
	}
}

func TestProviderTrustIdentityShowsWhyTheAPIRefusesToCreateIt(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		answer fakeapi.Response
		want   string
	}{
		"a provider without one": {missingIdentity("no_trust_identity", "OpenAI has no trust identity."), `OpenAI\s+has\s+no\s+trust\s+identity`},
		"a token without the right": {
			fakeapi.Problem(http.StatusForbidden, "forbidden", "Only an owner can create the identity"),
			`Only\s+an\s+owner\s+can\s+create`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("PUT "+trustIdentityPath, func(fakeapi.Request) fakeapi.Response { return tc.answer })
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      trustIdentityConfig(api, "openAi"),
					ExpectError: regexp.MustCompile(`Failed to create the trust identity(.|\n)*` + tc.want),
				}},
			})
		})
	}
}

// A refresh whose read fails for any other reason than a missing identity fails the plan with the API's message and
// leaves state alone.
func TestProviderTrustIdentityKeepsItsStateWhenARefreshFails(t *testing.T) {
	t.Parallel()
	const alerted = "Costnative cannot create GCP service accounts at the moment and has been alerted."
	var failing atomic.Bool
	api := fakeapi.New(t)
	answer := func(fakeapi.Request) fakeapi.Response {
		if failing.Load() {
			return fakeapi.Problem(http.StatusServiceUnavailable, "provider_unavailable", alerted)
		}
		return fakeapi.JSON(map[string]any{"provider": "gcp", "serviceAccountEmail": serviceAccountEmail})
	}
	api.Handle("PUT "+trustIdentityPath, answer)
	api.Handle("GET "+trustIdentityPath, answer)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: trustIdentityConfig(api, "gcp")},
			{
				PreConfig:   func() { failing.Store(true) },
				Config:      trustIdentityConfig(api, "gcp"),
				ExpectError: regexp.MustCompile(`Failed to read the trust identity(.|\n)*has\s+been\s+alerted`),
			},
			// The stored state, read by a plan that does not refresh: a refresh would
			// rebuild a state the failed one had rewritten, and hide the loss.
			{
				PreConfig: func() { failing.Store(false) },
				Config:    trustIdentityConfig(api, "gcp"),
				PlanOnly:  true,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPreRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(trustIdentity, plancheck.ResourceActionNoop),
						plancheck.ExpectKnownValue(trustIdentity, tfjsonpath.New("id"), knownvalue.StringExact("gcp")),
						plancheck.ExpectKnownValue(trustIdentity, tfjsonpath.New("service_account_email"), knownvalue.StringExact(serviceAccountEmail)),
						plancheck.ExpectKnownValue(trustIdentity, tfjsonpath.New("google_organization_id"), knownvalue.Null()),
					},
				},
			},
		},
	})
}
