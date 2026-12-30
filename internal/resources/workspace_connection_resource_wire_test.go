package resources_test

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testConnection       = "prv_0000000000000000000001"
	workspaceConnections = "/v1/workspace-connections"
	aLink                = "costnative_workspace_connection.w"
)

// workspaceConnectionFake serves /v1/workspace-connections. Like the API, it answers null for the
// whole connection, never an empty list. Given the connection's stored accounts, it resolves each ID as the API does,
// trimmed and ignoring case, keeps each account once, and answers the stored spelling.
func workspaceConnectionFake(api *fakeapi.Server, stored ...string) {
	resolve := func(raw any) any {
		accounts, _ := raw.([]any)
		if len(accounts) == 0 {
			return nil
		}
		resolved := make([]any, 0, len(accounts))
		for _, v := range accounts {
			id, _ := v.(string)
			if i := slices.IndexFunc(stored, func(s string) bool { return strings.EqualFold(s, strings.TrimSpace(id)) }); i >= 0 {
				v = stored[i]
			}
			if !slices.Contains(resolved, v) {
				resolved = append(resolved, v)
			}
		}
		return resolved
	}
	api.Collection(workspaceConnections, fakeapi.Collection{
		IDPrefix: "wpr_",
		Scope:    fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			return map[string]any{
				"workspaceId":    body["workspaceId"],
				"connectionId":   body["connectionId"],
				"connectionName": "AWS Organization",
				"provider":       "aws",
				"isEnabled":      body["isEnabled"] != false,
				"accountIds":     resolve(body["accountIds"]),
				"createdAt":      "2026-10-12T08:00:00Z",
			}
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			obj["accountIds"] = resolve(obj["accountIds"])
		},
	})
}

func workspaceConnectionConfig(api *fakeapi.Server, extra string) string {
	return workspaceConnectionConfigOf(api, testConnection, extra)
}

func workspaceConnectionConfigOf(api *fakeapi.Server, connection, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_workspace_connection" "w" {
  workspace_id  = %q
  connection_id = %q
%s}
`, testWorkspace, connection, extra)
}

func TestWorkspaceConnectionLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: workspaceConnectionConfig(api, "  account_ids = [\"111111111111\"]\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(aLink, "id", regexp.MustCompile(`^wpr_.{22}$`)),
					resource.TestCheckTypeSetElemAttr(aLink, "account_ids.*", "111111111111"),
					resource.TestCheckResourceAttr(aLink, "is_enabled", "true"),
					resource.TestCheckResourceAttr(aLink, "connection_name", "AWS Organization"),
					resource.TestCheckResourceAttr(aLink, "provider_key", "aws"),
					resource.TestCheckResourceAttr(aLink, "created_at", "2026-10-12T08:00:00Z"),
					func(*terraform.State) error {
						want := map[string]any{
							"workspaceId": testWorkspace, "connectionId": testConnection,
							"accountIds": []any{"111111111111"}, "isEnabled": true,
						}
						if create := api.LastRequest(http.MethodPost, workspaceConnections); !reflect.DeepEqual(create.Body, want) {
							return fmt.Errorf("create sent %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				Config:           workspaceConnectionConfig(api, "  account_ids = [\"333333333333\"]\n  is_enabled = false\n"),
				ConfigPlanChecks: updatesInPlace(aLink),
				Check: lastUpdate(t, api, workspaceConnections, map[string]any{
					"accountIds": []any{"333333333333"}, "isEnabled": false,
				}),
			},
			{
				ResourceName:      aLink,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					return testWorkspace + ":" + onlyID(t, api, workspaceConnections), nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(workspaceConnections); len(ids) != 0 {
				return fmt.Errorf("links left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// Without account_ids the workspace reads the whole connection, and without is_enabled the link is on.
func TestWorkspaceConnectionArgumentRemovedIsReset(t *testing.T) {
	t.Parallel()
	for attribute, c := range map[string]struct {
		set, field string
		reset      any
	}{
		"account_ids": {`["111111111111"]`, "accountIds", nil},
		"is_enabled":  {`false`, "isEnabled", true},
	} {
		t.Run(attribute, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceConnectionFake(api)
			testRemoval(t, removal{
				with:    workspaceConnectionConfig(api, fmt.Sprintf("  %s = %s\n", attribute, c.set)),
				without: workspaceConnectionConfig(api, ""),
				reset:   lastUpdate(t, api, workspaceConnections, map[string]any{c.field: c.reset}),
			})
		})
	}
}

// A link made switched off is one create, so it never collects in between.
func TestWorkspaceConnectionIsCreatedSwitchedOffInOneCall(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: workspaceConnectionConfig(api, "  is_enabled = false\n"),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(aLink, "is_enabled", "false"),
				resource.TestCheckNoResourceAttr(aLink, "account_ids"),
				func(*terraform.State) error {
					create := api.LastRequest(http.MethodPost, workspaceConnections)
					if _, sent := create.Body["accountIds"]; sent || create.Body["isEnabled"] != false {
						return fmt.Errorf("create sent %s", create.Raw)
					}
					if sent := writes(api); len(sent) != 1 {
						return fmt.Errorf("writes = %v, want the create alone", sent)
					}
					return nil
				},
			),
		}},
	})
}

// The API resolves an account ID trimmed and ignoring case and answers the spelling it stores, once, so
// a padded AWS account number, an upper-case Azure subscription ID or two spellings of one account all
// stay as the configuration wrote them, on create, update and refresh.
func TestWorkspaceConnectionKeepsTheConfiguredSpellingOfAnAccount(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api, "111111111111", "222222222222", "0f8fad5b-d9cb-469f-a165-70867728950e")
	created := workspaceConnectionConfig(api, `  account_ids = [" 111111111111", "0F8FAD5B-D9CB-469F-A165-70867728950E"]`+"\n")
	updated := workspaceConnectionConfig(api, `  account_ids = ["111111111111", "111111111111 ", "\t222222222222"]`+"\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: created,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(aLink, "account_ids.#", "2"),
					resource.TestCheckTypeSetElemAttr(aLink, "account_ids.*", " 111111111111"),
					resource.TestCheckTypeSetElemAttr(aLink, "account_ids.*", "0F8FAD5B-D9CB-469F-A165-70867728950E"),
				),
			},
			{Config: created, PlanOnly: true},
			{
				Config: updated,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(aLink, "account_ids.#", "3"),
					resource.TestCheckTypeSetElemAttr(aLink, "account_ids.*", "\t222222222222"),
				),
			},
			{Config: updated, PlanOnly: true},
		},
	})
}

// An empty set would read as the whole connection, the opposite of what it says.
func TestWorkspaceConnectionRefusesNoAccounts(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: workspaceConnectionConfig(api, "  account_ids = []\n"), PlanOnly: true,
			ExpectError: regexp.MustCompile(prose("set must contain at least 1 elements")),
		}},
	})
}

// Accounts chosen outside Terraform show as drift and are cleared back to the whole connection.
func TestWorkspaceConnectionAccountsChosenOutsideTerraformAreCleared(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	config := workspaceConnectionConfig(api, "")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					api.Update(workspaceConnections, onlyID(t, api, workspaceConnections), func(obj map[string]any) {
						obj["accountIds"] = []any{"444444444444"}
					})
				},
				Config:           config,
				ConfigPlanChecks: updatesInPlace(aLink),
				Check:            lastUpdate(t, api, workspaceConnections, map[string]any{"accountIds": nil}),
			},
		},
	})
}

func TestWorkspaceConnectionDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: workspaceConnectionConfig(api, "")},
			{
				PreConfig:          func() { api.Remove(workspaceConnections, onlyID(t, api, workspaceConnections)) },
				Config:             workspaceConnectionConfig(api, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestWorkspaceConnectionFailuresSurfaceTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	api.FailNext(http.MethodPost, workspaceConnections,
		fakeapi.Problem(http.StatusBadRequest, "Validation", "Account 999999999999 is not part of this connection"))
	fail := func(method string, status int, detail string) func() {
		return func() {
			api.FailNext(method, workspaceConnections+"/"+onlyID(t, api, workspaceConnections), fakeapi.Problem(status, "Validation", detail))
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      workspaceConnectionConfig(api, "  account_ids = [\"999999999999\"]\n"),
				ExpectError: regexp.MustCompile(`Failed to enable the connection in the workspace(.|\n)*Account\s+999999999999`),
			},
			{Config: workspaceConnectionConfig(api, "")},
			{
				PreConfig:   fail(http.MethodPatch, http.StatusBadRequest, "Account 888888888888 is not part of this connection"),
				Config:      workspaceConnectionConfig(api, "  account_ids = [\"888888888888\"]\n"),
				ExpectError: regexp.MustCompile(`Failed to update workspace connection(.|\n)*Account\s+888888888888`),
			},
			{
				PreConfig:   fail(http.MethodGet, http.StatusForbidden, "The token cannot view it"),
				Config:      workspaceConnectionConfig(api, ""),
				ExpectError: regexp.MustCompile(`Failed to read workspace connection(.|\n)*The\s+token\s+cannot\s+view\s+it`),
			},
			{
				PreConfig:   fail(http.MethodDelete, http.StatusForbidden, "The token cannot remove it"),
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete workspace connection(.|\n)*The\s+token\s+cannot\s+remove\s+it`),
			},
		},
	})
}

func TestWorkspaceConnectionImportNeedsTheWorkspace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	testImportRefused(t, aLink, workspaceConnectionConfig(api, ""), "wpr_0000000000000000000001", "wsp_...:wpr_...")
}

func TestWorkspaceConnectionCapabilityRefusalNamesTheCapability(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	links := func() string { return workspaceConnections }
	link := func() string { return workspaceConnections + "/" + onlyID(t, api, workspaceConnections) }

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: refuseNext(api, http.MethodPost, links, costnative.APITokenCapabilityAddWorkspaceConnection),
				Config:    workspaceConnectionConfig(api, ""),
				ExpectError: lacksCapability("Failed to enable the connection in the workspace",
					costnative.APITokenCapabilityAddWorkspaceConnection),
			},
			{Config: workspaceConnectionConfig(api, "")},
			{
				PreConfig:   refuseNext(api, http.MethodDelete, link, costnative.APITokenCapabilityRemoveWorkspaceConnection),
				Config:      workspaceConnectionConfig(api, ""),
				Destroy:     true,
				ExpectError: lacksCapability("Failed to delete workspace connection", costnative.APITokenCapabilityRemoveWorkspaceConnection),
			},
		},
	})
}

// What a workspace reads is the organization's to decide, so a workspace token turns a link off and
// destroys it, and is refused, before anything is written, creating one, changing its accounts and
// turning one that is off back on. An organization token needs manageConnections for those.
func TestWorkspaceConnectionReadingMoreIsTheOrganizations(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	const name = "costnative_workspace_connection"
	config := func(extra string) string {
		return workspaceConnectionConfig(api, "  account_ids = [\"111111111111\"]\n"+extra)
	}
	const off = "  is_enabled = false\n"
	more := workspaceConnectionConfig(api, "  account_ids = [\"111111111111\", \"222222222222\"]\n"+off)
	needsOrganization := regexp.MustCompile(`(?s)` + prose(name+" needs an organization token") + `.*` +
		prose("this is a workspace token for "+testWorkspace+"."))
	workspace := func() { api.Me(workspaceToken()) }
	organization := func(lacking ...costnative.APITokenCapability) func() {
		return func() { api.Me(without(lacking...)) }
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{PreConfig: workspace, Config: config(""), ExpectError: needsOrganization},
			{
				PreConfig: organization(costnative.APITokenCapabilityManageConnections), Config: config(""),
				ExpectError: refusal(name, "creating", costnative.APITokenCapabilityManageConnections),
			},
			{
				PreConfig: func() {
					if sent := writes(api); len(sent) != 0 {
						t.Errorf("writes = %v although each plan was refused", sent)
					}
					api.Me(without())
				},
				Config: config(""),
			},
			{
				PreConfig: workspace, Config: config(off),
				Check: lastUpdate(t, api, workspaceConnections, map[string]any{"isEnabled": false}),
			},
			{PreConfig: workspace, Config: config(""), ExpectError: needsOrganization},
			{
				PreConfig: organization(costnative.APITokenCapabilityManageConnections), Config: config(""),
				ExpectError: refusal(name, "updating", costnative.APITokenCapabilityManageConnections),
			},
			{PreConfig: workspace, Config: more, ExpectError: needsOrganization},
			{
				PreConfig: organization(costnative.APITokenCapabilityManageConnections), Config: more,
				ExpectError: refusal(name, "updating", costnative.APITokenCapabilityManageConnections),
			},
			{
				// A replacement deletes the link and creates it again, which is linking.
				PreConfig:   workspace,
				Config:      workspaceConnectionConfigOf(api, "prv_0000000000000000000002", "  account_ids = [\"111111111111\"]\n"+off),
				ExpectError: needsOrganization,
			},
			{
				// Accounts not known until apply may change, so they count as changed.
				PreConfig: workspace,
				Config: workspaceConnectionConfig(api, "  account_ids = [terraform_data.account.output]\n"+off) + `
resource "terraform_data" "account" {
  input = "111111111111"
}
`,
				ExpectError: needsOrganization,
			},
			{
				PreConfig: func() {
					if sent := writes(api); len(sent) != 2 {
						t.Errorf("writes = %v, want the create and the switch only", sent)
					}
					api.Me(without())
				},
				Config: config(""),
				Check:  lastUpdate(t, api, workspaceConnections, map[string]any{"isEnabled": true}),
			},
			{PreConfig: workspace, Config: config(""), Destroy: true},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(workspaceConnections); len(ids) != 0 {
				return fmt.Errorf("links left after a workspace token destroyed them: %v", ids)
			}
			return nil
		},
	})
}

func TestWorkspaceConnectionInAnotherWorkspaceIsReplaced(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceConnectionFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: workspaceConnectionConfig(api, "")},
			{
				Config: strings.Replace(workspaceConnectionConfig(api, ""), testWorkspace, otherWorkspace, 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(aLink, plancheck.ResourceActionReplace),
				}},
			},
		},
	})
}
