package resources_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

var (
	explicitWorkspaceLine = regexp.MustCompile(`(?m)^\s*workspace_id\s*=.*\n`)
	providerBlock         = regexp.MustCompile(`(?s)^provider "costnative" \{.*?\n\}\n`)
)

// withDefault makes workspace the provider's and keeps the resource's own workspace_id.
func withDefault(api *fakeapi.Server, config, workspace string) string {
	return providerBlock.ReplaceAllLiteralString(config, api.ProviderBlock(fmt.Sprintf("workspace_id = %q", workspace)))
}

// withoutWorkspace makes workspace the provider's and drops workspace_id from the resource.
func withoutWorkspace(api *fakeapi.Server, config, workspace string) string {
	return withDefault(api, explicitWorkspaceLine.ReplaceAllString(config, ""), workspace)
}

// A resource created in the provider's workspace records that workspace, so a later run whose provider
// names another one still reads, updates and deletes the original object instead of losing it from state
// and creating a duplicate.
func TestWorkspaceDefaultedResourcesKeepTheirWorkspace(t *testing.T) {
	t.Parallel()
	for _, r := range versionedInWorkspace() {
		t.Run(r.address, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			var created string
			original := resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(r.address, "workspace_id", testWorkspace),
				resource.TestCheckResourceAttrWith(r.address, "id", func(id string) error {
					if id != created {
						return fmt.Errorf("%s = %s, want the original %s", r.address, id, created)
					}
					return nil
				}),
			)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config:           withoutWorkspace(api, r.config(api, "First"), testWorkspace),
						ConfigPlanChecks: plansWorkspace(r.address, testWorkspace),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(r.address, "workspace_id", testWorkspace),
							func(*terraform.State) error {
								created = onlyID(t, api, r.path)
								return nil
							},
						),
					},
					{Config: withoutWorkspace(api, r.config(api, "First"), otherWorkspace), PlanOnly: true},
					{
						Config:           withoutWorkspace(api, r.config(api, "Second"), otherWorkspace),
						ConfigPlanChecks: updatesInPlace(r.address),
						Check:            original,
					},
				},
				CheckDestroy: func(*terraform.State) error {
					if ids := api.IDs(r.path); len(ids) != 0 {
						return fmt.Errorf("%s left %v after destroy under another provider workspace", r.address, ids)
					}
					return nil
				},
			})
		})
	}
}

// An import by the bare ID takes the workspace the API answers, whatever the provider's is.
func TestWorkspaceDefaultedResourcesImportTheWorkspaceTheAPIAnswers(t *testing.T) {
	t.Parallel()
	for _, r := range versionedInWorkspace() {
		t.Run(r.address, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: r.config(api, "First")},
					{
						Config:       withoutWorkspace(api, r.config(api, "First"), otherWorkspace),
						ResourceName: r.address, ImportState: true,
						ImportStateIdFunc: func(*terraform.State) (string, error) { return onlyID(t, api, r.path), nil },
						ImportStateCheck: func(states []*terraform.InstanceState) error {
							if len(states) != 1 || states[0].Attributes["workspace_id"] != testWorkspace {
								return fmt.Errorf("imported %v, want one in %s", states, testWorkspace)
							}
							return nil
						},
					},
				},
			})
		})
	}
}

// A configured workspace_id wins over the provider's and stays as configured.
func TestWorkspaceDefaultedResourcesKeepAnExplicitWorkspace(t *testing.T) {
	t.Parallel()
	for _, r := range versionedInWorkspace() {
		t.Run(r.address, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			config := withDefault(api, r.config(api, "First"), otherWorkspace)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: config, Check: resource.TestCheckResourceAttr(r.address, "workspace_id", testWorkspace)},
					{Config: config, PlanOnly: true},
				},
			})
		})
	}
}

// plansWorkspace holds the plan to name the workspace the object goes into.
func plansWorkspace(address, workspace string) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectKnownValue(address, tfjsonpath.New("workspace_id"), knownvalue.StringExact(workspace)),
	}}
}

// noWorkspace drops workspace_id from the resource and names none in the provider either.
func noWorkspace(api *fakeapi.Server, config string) string {
	return providerBlock.ReplaceAllLiteralString(explicitWorkspaceLine.ReplaceAllString(config, ""), api.ProviderBlock())
}

// Without a workspace nothing is created, not even what the same apply would create before it.
func TestWorkspaceDefaultedResourcesNeedAWorkspaceAtPlan(t *testing.T) {
	t.Parallel()
	for _, r := range versionedInWorkspace() {
		t.Run(r.address, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: noWorkspace(api, r.config(api, "First")), PlanOnly: true,
					ExpectError: regexp.MustCompile(`No workspace to create it in`),
				}},
			})
		})
	}
}

// A workspace token reaches one workspace, so an object that names none goes there.
func TestWorkspaceDefaultedResourcesTakeTheTokensWorkspace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	api.Me(workspaceToken())
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:           noWorkspace(api, folderConfig(api, "Finance")),
			ConfigPlanChecks: plansWorkspace("costnative_folder.f", testWorkspace),
			Check:            resource.TestCheckResourceAttr("costnative_folder.f", "workspace_id", testWorkspace),
		}},
	})
}

// A workspace the same apply creates is no missing one, whether the resource or the provider names it.
func TestWorkspaceDefaultedResourcesWaitForAWorkspaceKnownAfterApply(t *testing.T) {
	t.Parallel()
	later := fmt.Sprintf("\nresource \"terraform_data\" \"w\" {\n  input = %q\n}\n", testWorkspace)
	for name, config := range map[string]func(*fakeapi.Server) string{
		"of the resource": func(api *fakeapi.Server) string {
			return explicitWorkspaceLine.ReplaceAllLiteralString(folderConfig(api, "Finance"), "  workspace_id = terraform_data.w.output\n")
		},
		"of the provider": func(api *fakeapi.Server) string {
			return providerBlock.ReplaceAllLiteralString(explicitWorkspaceLine.ReplaceAllString(folderConfig(api, "Finance"), ""),
				api.ProviderBlock("workspace_id = terraform_data.w.output"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeFolders(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: config(api) + later,
					ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
						plancheck.ExpectUnknownValue("costnative_folder.f", tfjsonpath.New("workspace_id")),
					}},
					Check: resource.TestCheckResourceAttr("costnative_folder.f", "workspace_id", testWorkspace),
				}},
			})
		})
	}
}
