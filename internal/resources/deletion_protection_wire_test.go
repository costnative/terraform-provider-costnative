package resources_test

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/costnative/terraform-provider-costnative/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/path"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const unprotected = "  deletion_protection = false\n"

// protectedType is a resource whose destroy cannot be undone.
type protectedType struct {
	address, collection string
	fake                func(*fakeapi.Server)
	// config is the resource with attrs, and without credentials, which an import cannot read.
	config func(api *fakeapi.Server, attrs string) string
	// erased is what the refusal says is lost.
	erased string
	create func() fwresource.Resource
}

func protectedTypes() map[string]protectedType {
	return map[string]protectedType{
		"connection": {
			awsConnection, connections, connectionFake,
			func(api *fakeapi.Server, attrs string) string { return protectedConnection(api, "aws", attrs) },
			"the cost it has imported", resources.NewConnectionResource,
		},
		"workspace": {
			aWorkspace, workspaces, workspaceFake,
			func(api *fakeapi.Server, attrs string) string {
				return protectedWorkspace(api, attrs)
			},
			"its reports, dashboards and budgets", resources.NewWorkspaceResource,
		},
	}
}

func protectedConnection(api *fakeapi.Server, provider, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_connection" "aws" {
  provider_key = %q
  name         = "Production"
%s}
`, provider, attrs)
}

func protectedWorkspace(api *fakeapi.Server, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_workspace" "w" {
  name     = "Platform"
  currency = "EUR"
%s}
`, attrs)
}

func protectionRefusal(p protectedType) *regexp.Regexp {
	return regexp.MustCompile(`(?s)is protected from deletion.*` + prose(p.erased) + `.*` + prose("deletion_protection = false"))
}

// deletes expects the collection to have been sent n deletes.
func deletes(api *fakeapi.Server, collection string, n int) error {
	sent := 0
	for _, r := range api.Requests(http.MethodDelete, "") {
		if len(r.Path) > len(collection) && r.Path[:len(collection)] == collection {
			sent++
		}
	}
	if sent != n {
		return fmt.Errorf("%s was sent %d deletes, want %d", collection, sent, n)
	}
	return nil
}

// A destroy, and a block that is gone from the configuration, are refused while Terraform plans. The switch is
// Terraform's own: turning it off sends the API nothing, and the next destroy goes through.
func TestDeletionProtectionRefusesADestroyAtPlan(t *testing.T) {
	t.Parallel()
	for name, p := range protectedTypes() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			p.fake(api)
			untouched := func(*terraform.State) error {
				if sent := api.Requests(http.MethodPatch, ""); len(sent) != 0 {
					return fmt.Errorf("turning the protection off sent %s", sent[0].Raw)
				}
				return deletes(api, p.collection, 0)
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: p.config(api, ""),
						Check:  resource.TestCheckResourceAttr(p.address, "deletion_protection", "true"),
					},
					{Config: p.config(api, ""), Destroy: true, ExpectError: protectionRefusal(p)},
					{Config: api.ProviderBlock(), PlanOnly: true, ExpectError: protectionRefusal(p)},
					{
						Config:           p.config(api, unprotected),
						ConfigPlanChecks: updatesInPlace(p.address),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(p.address, "deletion_protection", "false"), untouched),
					},
					{Config: p.config(api, unprotected), PlanOnly: true},
				},
				CheckDestroy: func(*terraform.State) error { return deletes(api, p.collection, 1) },
			})
		})
	}
}

// Another vendor replaces the connection, which erases as much as a destroy. The protection has to be off in the
// state, by an apply of its own, and stay off in the configuration.
func TestDeletionProtectionRefusesAReplacementAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	p := protectedTypes()["connection"]
	refused := func(provider, attrs string) resource.TestStep {
		return resource.TestStep{Config: protectedConnection(api, provider, attrs), PlanOnly: true, ExpectError: protectionRefusal(p)}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: protectedConnection(api, "aws", "")},
			refused("gcp", ""),
			refused("gcp", unprotected),
			{
				Config: protectedConnection(api, "aws", unprotected),
				Check:  func(*terraform.State) error { return deletes(api, connections, 0) },
			},
			refused("gcp", ""),
			{
				Config: protectedConnection(api, "gcp", unprotected),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(awsConnection, plancheck.ResourceActionReplace),
				}},
				Check: func(*terraform.State) error { return deletes(api, connections, 1) },
			},
		},
	})
}

// The API holds no such switch, so an imported object, and one an older version of the provider applied, is
// protected as the default has it, and the configuration that leaves it out plans nothing.
func TestDeletionProtectionIsOnWhereTheStateHoldsNone(t *testing.T) {
	t.Parallel()
	for name, p := range protectedTypes() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			p.fake(api)
			var id string
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: p.config(api, unprotected),
						Check:  func(*terraform.State) error { id = onlyID(t, api, p.collection); return nil },
					},
					{
						ResourceName: p.address, Config: p.config(api, ""), ImportState: true,
						ImportStateIdFunc:       func(*terraform.State) (string, error) { return id, nil },
						ImportStateVerify:       true,
						ImportStateVerifyIgnore: []string{"deletion_protection"},
						ImportStateCheck:        importedProtected,
					},
				},
			})
		})
	}
}

func importedProtected(states []*terraform.InstanceState) error {
	if got := states[0].Attributes["deletion_protection"]; got != "true" {
		return fmt.Errorf("imported with deletion_protection %q, want true", got)
	}
	return nil
}

// Terraform plans a tainted object, and one named with -replace, as a new one, so no plan shows the provider that
// the old one goes. The delete itself refuses then, before it sends anything.
func TestDeletionProtectionStopsADeleteNoPlanShowed(t *testing.T) {
	t.Parallel()
	for name, p := range protectedTypes() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			r := p.create()
			var s fwresource.SchemaResponse
			r.Schema(ctx, fwresource.SchemaRequest{}, &s)
			state := tfsdk.State{Schema: s.Schema, Raw: tftypes.NewValue(s.Schema.Type().TerraformType(ctx), nil)}
			diags := state.SetAttribute(ctx, path.Root("id"), "x")
			diags.Append(state.SetAttribute(ctx, path.Root("deletion_protection"), true)...)
			if diags.HasError() {
				t.Fatal(diags)
			}

			var resp fwresource.DeleteResponse
			r.Delete(ctx, fwresource.DeleteRequest{State: state}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Fatal("the delete was not refused")
			}
			if got := resp.Diagnostics[0].Detail(); !regexp.MustCompile("terraform untaint").MatchString(got) {
				t.Errorf("the refusal does not say how to keep the object: %s", got)
			}
		})
	}
}
