package resources_test

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/costnative/terraform-provider-costnative/internal/resources"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	connections           = "/v1/connections"
	awsConnection         = "costnative_connection.aws"
	connectionRole        = "arn:aws:iam::123456789012:role/CostnativeBillingRole"
	connectionRotatedRole = "arn:aws:iam::123456789012:role/CostnativeBillingRoleV2"
)

// connectionFake serves /v1/connections. The API never returns the credentials, so the fake keeps them
// out of the object and a test reads them off the request. It returns the settings, {} for none, and an
// update replaces them whole.
func connectionFake(api *fakeapi.Server) {
	api.Collection(connections, fakeapi.Collection{
		IDPrefix:  "prv_",
		Versioned: true,
		Create: func(body map[string]any) map[string]any {
			return map[string]any{
				"category":               "cloud",
				"provider":               body["provider"],
				"name":                   trimmed(body["name"]),
				"description":            body["description"],
				"status":                 "active",
				"accountId":              "123456789012",
				"lastSyncAt":             "2026-10-01T06:00:00Z",
				"lastSyncStatus":         "completed",
				"nextSyncAt":             "2026-10-02T06:00:00Z",
				"syncIntervalMinutes":    body["syncIntervalMinutes"],
				"isAutomaticSyncEnabled": body["isAutomaticSyncEnabled"],
				"collectHourly":          body["collectHourly"],
				"repeatsConnectedBill":   body["repeatsConnectedBill"],
				"authenticationMethod":   body["authenticationMethod"],
				"settings":               storedSettings(body["settings"], nil),
				"customProvider":         storedCustomProvider(body["provider"], body["customProvider"]),
				"isSample":               false,
				"createdAt":              "2026-10-01T05:00:00Z",
			}
		},
		Apply: func(obj, body map[string]any) {
			settings := obj["settings"]
			if sent, ok := body["settings"]; ok {
				settings = storedSettings(sent, settings)
			}
			fakeapi.Merge(obj, body)
			delete(obj, "credentials")
			if sent, ok := body["customProvider"]; ok {
				obj["customProvider"] = storedCustomProvider(obj["provider"], sent)
			}
			obj["settings"] = settings
			obj["name"] = trimmed(obj["name"])
			obj["updatedAt"] = "2026-10-03T08:00:00Z"
		},
	})
}

// storedCustomProvider is what the API answers of a custom provider's setup: FOCUS files where a write names none, and
// null for every other provider.
func storedCustomProvider(provider, sent any) any {
	if provider != "custom" {
		return nil
	}
	setup, _ := sent.(map[string]any)
	if setup == nil {
		return map[string]any{"uploadFormat": "focusCsv", "hetznerCustomerNumber": nil, "columnMapping": nil}
	}
	if mapping, _ := setup["columnMapping"].(map[string]any); mapping != nil {
		for name, none := range map[string]any{"values": map[string]any{}, "tags": []any{}} {
			if mapping[name] == nil {
				mapping[name] = none
			}
		}
	}
	return setup
}

// sentSettings is the settings a write names as the API answers them, each value trimmed.
func sentSettings(sent any) map[string]any {
	settings := map[string]any{}
	named, _ := sent.(map[string]any)
	for name, value := range named {
		settings[name] = trimmed(value)
	}
	return settings
}

// storedSettings is what the API stores and answers of the settings a write names: an AWS export without its prefix
// or name keeps the one stored for the same bucket, and takes the default of a new one.
func storedSettings(sent, stored any) map[string]any {
	settings := sentSettings(sent)
	bucket, named := settings["export_bucket"]
	if !named {
		return settings
	}
	kept, _ := stored.(map[string]any)
	for name, byDefault := range map[string]string{"export_prefix": "default", "export_name": "default-focus"} {
		if _, given := settings[name]; given {
			continue
		}
		settings[name] = byDefault
		if value, held := kept[name]; held && kept["export_bucket"] == bucket {
			settings[name] = value
		}
	}
	return settings
}

// connectionConfig is an AWS connection named AWS prod with attrs beside its role.
func connectionConfig(api *fakeapi.Server, attrs string) string {
	return connectionConfigAs(api, "AWS prod", connectionRole, attrs)
}

func connectionConfigAs(api *fakeapi.Server, name, role, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_connection" "aws" {
  deletion_protection = false
  provider_key = "aws"
  name         = %q
  credentials  = { role_arn = %q }
%s}
`, name, role, attrs)
}

func TestConnectionLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: connectionConfig(api, `  description = "Billing account"
  settings    = { export_bucket = "cur-exports", export_bucket_region = "eu-west-1" }
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(awsConnection, "id", regexp.MustCompile(`^prv_.{22}$`)),
					resource.TestCheckResourceAttr(awsConnection, "provider_key", "aws"),
					resource.TestCheckResourceAttr(awsConnection, "credentials.role_arn", connectionRole),
					resource.TestCheckResourceAttr(awsConnection, "description", "Billing account"),
					resource.TestCheckResourceAttr(awsConnection, "account_id", "123456789012"),
					resource.TestCheckResourceAttr(awsConnection, "sync_interval_minutes", "1440"),
					resource.TestCheckResourceAttr(awsConnection, "is_automatic_sync_enabled", "true"),
					resource.TestCheckResourceAttr(awsConnection, "collect_hourly", "false"),
					resource.TestCheckResourceAttr(awsConnection, "repeats_connected_bill", "false"),
					resource.TestCheckResourceAttr(awsConnection, "created_at", "2026-10-01T05:00:00Z"),
					func(*terraform.State) error {
						want := map[string]any{
							"provider": "aws", "name": "AWS prod", "description": "Billing account",
							"authenticationMethod": "providerDefault",
							"credentials":          map[string]any{"role_arn": connectionRole},
							"settings":             map[string]any{"export_bucket": "cur-exports", "export_bucket_region": "eu-west-1"},
							"syncIntervalMinutes":  float64(1440), "isAutomaticSyncEnabled": true,
							"collectHourly": false, "repeatsConnectedBill": false,
						}
						if create := api.LastRequest(http.MethodPost, connections); !reflect.DeepEqual(create.Body, want) {
							return fmt.Errorf("create sent %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				// Rotating the role, removing the description and syncing hourly is one update in place, and
				// everything unchanged stays out of it.
				Config: connectionConfigAs(api, "AWS prod", connectionRotatedRole, `  settings               = { export_bucket = "cur-exports", export_bucket_region = "eu-west-1" }
  sync_interval_minutes = 60
`),
				ConfigPlanChecks: updatesInPlace(awsConnection),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(awsConnection, "description"),
					resource.TestCheckResourceAttr(awsConnection, "sync_interval_minutes", "60"),
					lastUpdate(t, api, connections, map[string]any{
						"description": nil, "syncIntervalMinutes": float64(60),
						"credentials": map[string]any{"role_arn": connectionRotatedRole},
					}),
				),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(connections); len(ids) != 0 {
				return fmt.Errorf("connections left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// The secrets go to the API with the identifiers beside them, as the one map it takes, and a changed
// secret sends both again.
func TestConnectionSendsBothCredentialMapsAsOne(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	config := func(secret string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_connection" "azure" {
  deletion_protection = false
  provider_key       = "azure"
  name               = "Azure"
  credentials        = { tenant_id = "t-1", client_id = "c-1" }
  secret_credentials = { client_secret = %q }
}
`, secret)
	}
	fields := func(secret string) map[string]any {
		return map[string]any{"tenant_id": "t-1", "client_id": "c-1", "client_secret": secret}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config("one"),
				Check: func(*terraform.State) error {
					if sent := api.LastRequest(http.MethodPost, connections).Body["credentials"]; !reflect.DeepEqual(sent, fields("one")) {
						return fmt.Errorf("create sent credentials %v, want %v", sent, fields("one"))
					}
					return nil
				},
			},
			{Config: config("two"), Check: lastUpdate(t, api, connections, map[string]any{"credentials": fields("two")})},
			{Config: config("two"), PlanOnly: true},
		},
	})
}

func TestConnectionRefusesCredentialsInTheWrongPlace(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ credentials, secrets, refusal string }{
		"a secret in the map a plan shows": {
			`{ tenant_id = "t-1", client_secret = "s-1" }`, `{}`, "client_secret is a secret, and plans show credentials."},
		"the method among the credentials": {
			`{ tenant_id = "t-1", authentication = "federated" }`, `{}`, "Remove authentication from credentials"},
		"a key in the map a plan shows": {`{ admin_key = "s-1" }`, `{}`, "admin_key is a secret, and plans show credentials."},
		"one field in both maps": {
			`{ tenant_id = "t-1" }`, `{ tenant_id = "t-2" }`, "tenant_id is in credentials and in secret_credentials."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			connectionFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_connection" "azure" {
  deletion_protection = false
  provider_key       = "azure"
  name               = "Azure"
  credentials        = %s
  secret_credentials = %s
}
`, c.credentials, c.secrets),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(prose(c.refusal)),
				}},
			})
		})
	}
}

// A public key is an identifier, not a secret.
func TestConnectionTakesAPublicKeyAsACredential(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{Config: api.ProviderBlock() + `
resource "costnative_connection" "atlas" {
  deletion_protection = false
  provider_key       = "mongoDbAtlas"
  name               = "Atlas"
  credentials        = { public_key = "p-1" }
  secret_credentials = { private_key = "s-1" }
}
`}},
	})
}

func TestConnectionProviderOutsideTheContractIsRefusedAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
resource "costnative_connection" "aws" {
  deletion_protection = false
  provider_key = "Aws"
  name         = "AWS prod"
}
`,
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`value must be one of`),
		}},
	})
}

// Credentials are not read back, so an import starts without them and the next apply sends the
// configuration's, in place. The settings are, so the same ones are not sent again.
func TestConnectionIsImportedByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	const id = "prv_0000000000000000000042"
	api.Put(connections, id, map[string]any{
		"category": "cloud", "provider": "aws", "name": "AWS prod", "status": "active", "accountId": "123456789012",
		"syncIntervalMinutes": 1440, "isAutomaticSyncEnabled": true, "collectHourly": false, "repeatsConnectedBill": false,
		"settings": map[string]any{"export_bucket": "cur-exports"}, "isSample": false, "createdAt": "2026-10-01T05:00:00Z",
		"authenticationMethod": "providerDefault",
	})
	config := connectionConfig(api, "  settings = { export_bucket = \"cur-exports\" }\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{ResourceName: awsConnection, Config: config, ImportState: true, ImportStateId: id, ImportStatePersist: true},
			{
				Config:           config,
				ConfigPlanChecks: updatesInPlace(awsConnection),
				Check: lastUpdate(t, api, connections, map[string]any{
					"credentials": map[string]any{"role_arn": connectionRole},
				}),
			},
			{Config: config, PlanOnly: true},
		},
	})
	testImportRefused(t, awsConnection, config, "aws", "prv_...")
}

// Each optional argument, once removed, goes back to what a new connection has, by an update in place
// that sends that field alone.
func TestConnectionArgumentRemovedIsReset(t *testing.T) {
	t.Parallel()
	for attribute, c := range map[string]struct {
		set, field string
		reset      any
	}{
		"description":               {`"Billing account"`, "description", nil},
		"settings":                  {`{ export_bucket = "cur-exports" }`, "settings", nil},
		"sync_interval_minutes":     {`60`, "syncIntervalMinutes", float64(1440)},
		"is_automatic_sync_enabled": {`false`, "isAutomaticSyncEnabled", true},
		"collect_hourly":            {`true`, "collectHourly", false},
		"repeats_connected_bill":    {`true`, "repeatsConnectedBill", false},
	} {
		t.Run(attribute, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			connectionFake(api)
			testRemoval(t, removal{
				with:    connectionConfig(api, fmt.Sprintf("  %s = %s\n", attribute, c.set)),
				without: connectionConfig(api, ""),
				reset:   lastUpdate(t, api, connections, map[string]any{c.field: c.reset}),
			})
		})
	}
}

// An empty settings map clears them as a removed one does.
func TestConnectionSettingsEmptiedAreCleared(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	testRemoval(t, removal{
		with:    connectionConfig(api, "  settings = { export_bucket = \"cur-exports\" }\n"),
		without: connectionConfig(api, "  settings = {}\n"),
		reset:   lastUpdate(t, api, connections, map[string]any{"settings": nil}),
	})
}

// Settings changed outside Terraform are read and set back whole.
func TestConnectionSettingsChangedOutsideTerraformAreSetBack(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	config := connectionConfig(api, "  settings = { export_bucket = \"cur-exports\" }\n")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      connectionConfig(api, "  settings = { export_bucket = \"\" }\n"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`is blank`),
			},
			{Config: config},
			{
				PreConfig: func() {
					api.Update(connections, onlyID(t, api, connections), func(obj map[string]any) {
						obj["settings"] = map[string]any{"export_bucket": "elsewhere", "export_prefix": "cur"}
					})
				},
				Config:           config,
				ConfigPlanChecks: updatesInPlace(awsConnection),
				Check:            lastUpdate(t, api, connections, map[string]any{"settings": map[string]any{"export_bucket": "cur-exports"}}),
			},
			{Config: config, PlanOnly: true},
			{Config: connectionConfig(api, "  settings = { export_bucket = \" cur-exports \" }\n")},
			{Config: connectionConfig(api, "  settings = { export_bucket = \" cur-exports \" }\n"), PlanOnly: true},
		},
	})
}

// The API stores an AWS export's prefix and name when the configuration leaves them out. They are no change to
// plan, while one the configuration does name is still set back.
func TestConnectionExportNamesFilledInByTheAPIAreNoChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	stores := func(settings map[string]any) func() {
		return func() {
			api.Update(connections, onlyID(t, api, connections), func(obj map[string]any) { obj["settings"] = settings })
		}
	}
	config := connectionConfig(api, "  settings = { export_bucket = \"cur-exports\" }\n")
	named := connectionConfig(api, "  settings = { export_bucket = \"cur-exports\", export_prefix = \"cur\" }\n")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: stores(map[string]any{"export_bucket": "cur-exports", "export_prefix": "stored", "export_name": "stored-focus"}),
				Config:    config,
				PlanOnly:  true,
			},
			{Config: named},
			{
				PreConfig:        stores(map[string]any{"export_bucket": "cur-exports", "export_prefix": "moved", "export_name": "stored-focus"}),
				Config:           named,
				ConfigPlanChecks: updatesInPlace(awsConnection),
				Check: lastUpdate(t, api, connections, map[string]any{
					"settings": map[string]any{"export_bucket": "cur-exports", "export_prefix": "cur"},
				}),
			},
		},
	})
}

// A name taken out of the configuration stays stored while the bucket stays, which settles without a change left to
// plan. Another bucket starts from the defaults.
func TestConnectionExportNameRemovedStaysUntilTheBucketMoves(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	stored := func(want map[string]any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			obj, _ := api.Get(connections, onlyID(t, api, connections))
			if got := obj["settings"]; !reflect.DeepEqual(got, want) {
				return fmt.Errorf("stored settings = %v, want %v", got, want)
			}
			return nil
		}
	}
	bucketOnly := connectionConfig(api, "  settings = { export_bucket = \"cur-exports\" }\n")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: connectionConfig(api, "  settings = { export_bucket = \"cur-exports\", export_prefix = \"cur\" }\n")},
			{
				Config: bucketOnly,
				Check:  stored(map[string]any{"export_bucket": "cur-exports", "export_prefix": "cur", "export_name": "default-focus"}),
			},
			{Config: bucketOnly, PlanOnly: true},
			{
				Config: connectionConfig(api, "  settings = { export_bucket = \"moved-exports\" }\n"),
				Check:  stored(map[string]any{"export_bucket": "moved-exports", "export_prefix": "default", "export_name": "default-focus"}),
			},
		},
	})
}

// Every setting asked for at create is in the create, so no update follows it.
func TestConnectionCreateCarriesEverySwitch(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	config := connectionConfig(api, `  sync_interval_minutes    = 10080
  is_automatic_sync_enabled = false
  collect_hourly            = true
  repeats_connected_bill    = true
`)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(*terraform.State) error {
					create := api.LastRequest(http.MethodPost, connections)
					if create.Body["syncIntervalMinutes"] != float64(10080) || create.Body["isAutomaticSyncEnabled"] != false ||
						create.Body["collectHourly"] != true || create.Body["repeatsConnectedBill"] != true {
						return fmt.Errorf("create sent %s", create.Raw)
					}
					if sent := writes(api); len(sent) != 1 {
						return fmt.Errorf("writes = %v, want the create alone", sent)
					}
					return nil
				},
			},
			{Config: config, PlanOnly: true},
		},
	})
}

// An empty description is stored as one. Removing one, configuring an empty one and removing that again
// each settle without a change left to plan.
func TestConnectionDescriptionClearedAndEmptiedStaysConsistent(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	stored := func(want any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			if obj, _ := api.Get(connections, onlyID(t, api, connections)); obj["description"] != want {
				return fmt.Errorf("stored description = %#v, want %#v", obj["description"], want)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: connectionConfig(api, "  description = \"Billing account\"\n")},
			{Config: connectionConfig(api, ""), Check: stored(nil)},
			{
				Config: connectionConfig(api, "  description = \"\"\n"),
				Check:  resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(awsConnection, "description", ""), stored("")),
			},
			{
				Config: connectionConfig(api, ""),
				Check:  resource.ComposeAggregateTestCheckFunc(resource.TestCheckNoResourceAttr(awsConnection, "description"), stored(nil)),
			},
		},
	})
}

// The API trims a connection's name. Neither the spaces nor a rename may replace the connection, which
// would lose the cost it has collected.
func TestConnectionRenameIsAnUpdateInPlaceAndKeepsItsSpaces(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	spaced := connectionConfigAs(api, " AWS prod\n", connectionRole, "")
	renamed := connectionConfigAs(api, "AWS production ", connectionRole, "")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: spaced, Check: resource.TestCheckResourceAttr(awsConnection, "name", " AWS prod\n")},
			{Config: spaced, PlanOnly: true},
			{
				Config:           renamed,
				ConfigPlanChecks: updatesInPlace(awsConnection),
				Check:            lastUpdate(t, api, connections, map[string]any{"name": "AWS production "}),
			},
			{Config: renamed, PlanOnly: true},
		},
	})
}

// The API stores the vendor's name for a blank one, which would leave the connection behind an apply that
// failed as inconsistent, so nothing may be sent.
func TestConnectionBlankNameIsRefusedAtPlan(t *testing.T) {
	t.Parallel()
	for _, name := range []string{" ", "\t\n"} {
		api := fakeapi.New(t)
		connectionFake(api)
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config:      connectionConfigAs(api, name, connectionRole, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`name is blank`),
			}},
		})
		if sent := api.Requests(http.MethodPost, connections); len(sent) != 0 {
			t.Errorf("a connection named %q was sent to the API", name)
		}
	}
}

func TestConnectionToAnotherProviderIsReplaced(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	config := func(key string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_connection" "aws" {
  deletion_protection = false
  provider_key       = %q
  name               = "Usage"
  secret_credentials = { admin_key = "s-1" }
}
`, key)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config("openAi")},
			{
				Config: config("anthropic"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(awsConnection, plancheck.ResourceActionReplace),
				}},
			},
		},
	})
}

func TestConnectionDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: connectionConfig(api, "")},
			{
				PreConfig:          func() { api.Remove(connections, onlyID(t, api, connections)) },
				Config:             connectionConfig(api, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestConnectionAPIErrorsBecomeDiagnostics(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	api.FailNext(http.MethodPost, connections, fakeapi.Response{
		Status: http.StatusBadRequest,
		Body: map[string]any{
			"title": "Bad Request", "status": 400, "code": "validation_failed", "isRetryable": false,
			"errors": []any{map[string]any{"field": "credentials.role_arn", "reason": "Role cannot be assumed", "code": "assume_role_failed"}},
		},
	})
	fail := func(method string, status int, code, detail string) func() {
		return func() {
			api.FailNext(method, connections+"/"+onlyID(t, api, connections), fakeapi.Problem(status, code, detail))
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				// A failure other than access pending is not retried.
				Config:      connectionConfig(api, ""),
				ExpectError: regexp.MustCompile(`Failed to create connection(.|\n)*Role\s+cannot\s+be\s+assumed`),
			},
			{Config: connectionConfig(api, "")},
			{
				PreConfig:   fail(http.MethodPatch, http.StatusBadRequest, "validation_failed", "Pick another frequency"),
				Config:      connectionConfig(api, "  sync_interval_minutes = 61\n"),
				ExpectError: regexp.MustCompile(`Failed to update connection(.|\n)*Pick\s+another\s+frequency`),
			},
			{
				PreConfig:   fail(http.MethodGet, http.StatusUnauthorized, "unauthorized", "The API token was revoked"),
				Config:      connectionConfig(api, ""),
				ExpectError: regexp.MustCompile(`Failed to read connection(.|\n)*The\s+API\s+token\s+was\s+revoked`),
			},
			{
				PreConfig:   fail(http.MethodDelete, http.StatusConflict, "conflict", "Connection still has linked accounts"),
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete connection(.|\n)*Connection\s+still\s+has\s+linked\s+accounts`),
			},
		},
	})
}

// A 404 the API answers with a code other than not_found, as for a path the deployed API does not
// serve when the provider is newer than it, says nothing about the object: a refresh that took it as
// gone would forget a connection that still exists, and a destroy would leave it running unmanaged.
func TestConnectionOnARouteTheAPIDoesNotServeIsNeitherForgottenNorDeleted(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	unserved := func(method string) func() {
		return func() {
			api.FailNext(method, connections+"/"+onlyID(t, api, connections),
				fakeapi.Problem(http.StatusNotFound, "operation_not_found", "No operation matches this path"))
		}
	}
	config := connectionConfig(api, "")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig:   unserved(http.MethodGet),
				Config:      config,
				ExpectError: regexp.MustCompile(`Failed to read connection(.|\n)*No\s+operation\s+matches\s+this\s+path`),
			},
			// Still in state and on the API: the next plan is empty.
			{Config: config, PlanOnly: true},
			{
				PreConfig:   unserved(http.MethodDelete),
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete connection(.|\n)*No\s+operation\s+matches\s+this\s+path`),
			},
			{Config: config, PlanOnly: true},
		},
	})
}

// A rotated role the API refuses as access pending, as one made seconds earlier in the same apply, is
// sent again, under the same condition, until the API stores it, as a create's is. It waits out one
// real retry interval.
func TestConnectionRotationRefusedAsAccessPendingIsSentAgain(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: connectionConfig(api, "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, connections+"/"+onlyID(t, api, connections),
						credentialsRefused("aws_access_pending", "Costnative could not assume the role."))
				},
				Config: connectionConfigAs(api, "AWS prod", connectionRotatedRole, ""),
				Check: func(*terraform.State) error {
					updates := api.Requests(http.MethodPatch, connections+"/"+onlyID(t, api, connections))
					if len(updates) != 2 {
						return fmt.Errorf("updates = %d, want the refused one and its retry", len(updates))
					}
					for _, update := range updates {
						fields, _ := update.Body["credentials"].(map[string]any)
						if fields["role_arn"] != connectionRotatedRole || update.Header.Get("If-Match") != updates[0].Header.Get("If-Match") {
							return fmt.Errorf("update %s with If-Match %q, want the rotated role under the first condition", update.Raw, update.Header.Get("If-Match"))
						}
					}
					return nil
				},
			},
		},
	})
}

func credentialsRefused(code, reason string) fakeapi.Response {
	entry := map[string]any{"field": "credentials", "reason": reason}
	if code != "" {
		entry["code"] = code
	}
	return fakeapi.Response{
		Status: http.StatusBadRequest,
		Body: map[string]any{
			"title": "Bad Request", "status": http.StatusBadRequest, "code": "validation_failed", "isRetryable": false,
			"detail": reason, "errors": []any{entry},
		},
	}
}

// Only a grant or role still propagating is sent again. Any other refusal of a rotation, the
// unreachable code among them, fails the apply on its one request.
func TestConnectionUpdateDoesNotRetryOtherRefusals(t *testing.T) {
	t.Parallel()
	for name, code := range map[string]string{"uncoded": "", "unreachable": "provider_unreachable"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			connectionFake(api)
			var path string

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: connectionConfig(api, "")},
					{
						PreConfig: func() {
							path = connections + "/" + onlyID(t, api, connections)
							api.FailNext(http.MethodPatch, path, credentialsRefused(code, "The role was refused."))
						},
						Config:      connectionConfigAs(api, "AWS prod", connectionRotatedRole, ""),
						ExpectError: regexp.MustCompile(`Failed to update connection(.|\n)*The\s+role\s+was\s+refused`),
					},
				},
			})

			if updates := api.Requests(http.MethodPatch, path); len(updates) != 1 {
				t.Fatalf("updates = %d, want the one refused request", len(updates))
			}
		})
	}
}

// syncWrites is what a sync writes to a connection. None of it is an attribute of the resource.
func syncWrites(obj map[string]any) {
	obj["status"] = "error"
	obj["lastSyncAt"] = "2026-10-05T12:00:00Z"
	obj["lastSyncStatus"] = "failed"
	obj["nextSyncAt"] = "2026-10-05T13:00:00Z"
	obj["updatedAt"] = "2026-10-05T12:00:00Z"
}

// syncedBefore makes Costnative sync the only connection just before the next request for method, as
// collection does on its schedule, which moves the connection's version. It returns the version the
// sync leaves.
func syncedBefore(t *testing.T, api *fakeapi.Server, method string) *string {
	t.Helper()
	id := onlyID(t, api, connections)
	var syncedTag string
	api.BeforeNext(method, connections+"/"+id, func() {
		api.Update(connections, id, syncWrites)
		syncedTag = api.ETag(connections, id)
	})
	return &syncedTag
}

// A sync between Terraform's read and its write moves the connection's version but changes nothing
// Terraform manages, so the update and the destroy each apply on their one retry, which carries the
// version the sync left.
func TestConnectionUpdateAndDeleteApplyOverABackgroundSync(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	var syncedTag *string
	var id string
	retriedWith := func(method string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			sent := api.Requests(method, connections+"/"+id)
			if len(sent) != 2 {
				return fmt.Errorf("sent %d %s, want the refused one and one retry", len(sent), method)
			}
			if got := sent[1].Header.Get("If-Match"); got == "" || got != *syncedTag {
				return fmt.Errorf("retry sent If-Match %q, want the version the sync left %q", got, *syncedTag)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: connectionConfig(api, "")},
			{
				PreConfig: func() {
					id = onlyID(t, api, connections)
					syncedTag = syncedBefore(t, api, http.MethodPatch)
				},
				Config: connectionConfig(api, "  description = \"Billing account\"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					retriedWith(http.MethodPatch),
					resource.TestCheckResourceAttr(awsConnection, "description", "Billing account"),
				),
			},
			{
				PreConfig: func() { syncedTag = syncedBefore(t, api, http.MethodDelete) },
				Config:    api.ProviderBlock(),
				Check: resource.ComposeAggregateTestCheckFunc(
					retriedWith(http.MethodDelete),
					func(*terraform.State) error {
						if ids := api.IDs(connections); len(ids) != 0 {
							return fmt.Errorf("connections = %v, want the destroy to delete it", ids)
						}
						return nil
					},
				),
			},
		},
	})
}

// An edit to what Terraform manages still stops the apply when a sync lands beside it, and a sync
// landing again before the retry stops it too: the write is retried once, not looped.
func TestConnectionChangedOutsideTerraformStillRefusesBesideABackgroundSync(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	refused := regexp.MustCompile(`Connection changed outside Terraform`)
	editedBefore := func(method, name string) {
		id := onlyID(t, api, connections)
		api.BeforeNext(method, connections+"/"+id, func() {
			api.Update(connections, id, func(obj map[string]any) {
				obj["name"] = name
				obj["lastSyncAt"] = "2026-10-05T12:00:00Z"
			})
		})
	}
	described := connectionConfig(api, "  description = \"Billing account\"\n")
	var before int
	updates := func() int { return len(api.Requests(http.MethodPatch, connections+"/"+onlyID(t, api, connections))) }

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: connectionConfig(api, "")},
			{
				PreConfig: func() {
					before = updates()
					editedBefore(http.MethodPatch, "AWS staging")
				},
				Config:      described,
				ExpectError: refused,
			},
			{
				PreConfig: func() {
					if sent := updates() - before; sent != 1 {
						t.Errorf("sent %d updates over the edit, want the refused one alone", sent)
					}
					if obj, _ := api.Get(connections, onlyID(t, api, connections)); obj["name"] != "AWS staging" || obj["description"] != nil {
						t.Errorf("connection = %v, want the edit kept and the update not applied", obj)
					}
					before = updates()
					syncedBefore(t, api, http.MethodPatch)
					syncedBefore(t, api, http.MethodPatch)
				},
				Config:      described,
				ExpectError: refused,
			},
			{
				PreConfig: func() {
					if sent := updates() - before; sent != 2 {
						t.Errorf("sent %d updates over two syncs, want the refused one and one retry", sent)
					}
					editedBefore(http.MethodDelete, "AWS archive")
				},
				Config:      api.ProviderBlock(),
				ExpectError: refused,
			},
			{
				PreConfig: func() {
					if ids := api.IDs(connections); len(ids) != 1 {
						t.Errorf("connections = %v, want the refused destroy to keep it", ids)
					}
				},
				Config: api.ProviderBlock(),
			},
		},
	})
}

// A connection deleted elsewhere after its destroy was refused as stale is gone when read again, so
// the destroy succeeds rather than retrying or reporting a change.
func TestConnectionDestroyRefusedAsStaleSucceedsWhenTheConnectionIsGone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	connectionFake(api)
	var deleted string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: connectionConfig(api, "")},
			{
				PreConfig: func() {
					deleted = onlyID(t, api, connections)
					api.FailNext(http.MethodDelete, connections+"/"+deleted,
						fakeapi.Problem(http.StatusPreconditionFailed, "precondition_failed", "The resource changed since it was read"))
					api.BeforeNext(http.MethodDelete, connections+"/"+deleted, func() { api.Remove(connections, deleted) })
				},
				Config: api.ProviderBlock(),
				Check: func(*terraform.State) error {
					if deletes := api.Requests(http.MethodDelete, connections+"/"+deleted); len(deletes) != 1 {
						return fmt.Errorf("sent %d deletes, want the refused one alone", len(deletes))
					}
					return nil
				},
			},
		},
	})
}

// A stale destroy is retried over what a sync writes, and refused over a change to any attribute the
// API returns, even with a whole sync landing beside it. Every attribute of the resource must be
// listed here, so a new one is classified before it ships.
func TestConnectionStaleDestroyIsRetriedOnlyOverWhatASyncWrites(t *testing.T) {
	t.Parallel()
	flip := func(field string) func(obj map[string]any) {
		return func(obj map[string]any) { obj[field] = obj[field] != true }
	}
	edits := map[string]func(obj map[string]any){
		"provider_key":          func(obj map[string]any) { obj["provider"] = "azure" },
		"name":                  func(obj map[string]any) { obj["name"] = "AWS staging" },
		"description":           func(obj map[string]any) { obj["description"] = "Edited elsewhere" },
		"authentication_method": func(obj map[string]any) { obj["authenticationMethod"] = "federated" },
		"custom_provider": func(obj map[string]any) {
			obj["customProvider"] = map[string]any{"uploadFormat": "eInvoice", "hetznerCustomerNumber": nil, "columnMapping": nil}
		},
		"account_id":                func(obj map[string]any) { obj["accountId"] = "210987654321" },
		"sync_interval_minutes":     func(obj map[string]any) { obj["syncIntervalMinutes"] = 4321 },
		"is_automatic_sync_enabled": flip("isAutomaticSyncEnabled"),
		"collect_hourly":            flip("collectHourly"),
		"repeats_connected_bill":    flip("repeatsConnectedBill"),
		"settings":                  func(obj map[string]any) { obj["settings"] = map[string]any{"export_bucket": "elsewhere"} },
		"created_at":                func(obj map[string]any) { obj["createdAt"] = "2026-09-01T05:00:00Z" },
	}
	// The API never returns credentials and holds no deletion_protection, and the read again addresses the connection by
	// its ID.
	unread := []string{"id", "credentials", "secret_credentials", "deletion_protection"}
	requireEveryAttributeListed(t, resources.ConnectionResourceModel{}, edits, nil, unread)

	for attribute, edit := range edits {
		t.Run(attribute, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			connectionFake(api)
			destroyChangedBefore(t, api, connections, connectionConfig(api, ""), func(obj map[string]any) {
				syncWrites(obj)
				edit(obj)
			}, regexp.MustCompile(`Connection changed outside Terraform`))
		})
	}
	t.Run("a sync alone", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		connectionFake(api)
		destroyChangedBefore(t, api, connections, connectionConfig(api, ""), syncWrites, nil)
	})
}

// The method is read back, so one changed in the console shows as drift, and another one goes with the credentials it
// signs in with, which the API asks for.
func TestConnectionAuthenticationMethodIsReadBackAndSentWithItsCredentials(t *testing.T) {
	t.Parallel()
	const azure = "costnative_connection.azure"
	api := fakeapi.New(t)
	connectionFake(api)
	config := func(attrs string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_connection" "azure" {
  deletion_protection = false
  provider_key = "azure"
  name         = "Azure"
  credentials  = { tenant_id = "t-1", client_id = "c-1" }
%s}
`, attrs)
	}
	federated := config("  authentication_method = \"federated\"\n")
	identifiers := map[string]any{"tenant_id": "t-1", "client_id": "c-1"}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: federated,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(azure, "authentication_method", "federated"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, connections)
						if create.Body["authenticationMethod"] != "federated" || !reflect.DeepEqual(create.Body["credentials"], identifiers) {
							return fmt.Errorf("create sent %s", create.Raw)
						}
						return nil
					},
				),
			},
			{Config: federated, PlanOnly: true},
			{
				PreConfig: func() {
					api.Update(connections, onlyID(t, api, connections), func(obj map[string]any) { obj["authenticationMethod"] = "providerDefault" })
				},
				Config:           federated,
				ConfigPlanChecks: updatesInPlace(azure),
				Check:            lastUpdate(t, api, connections, map[string]any{"authenticationMethod": "federated", "credentials": identifiers}),
			},
			{
				Config: config("  secret_credentials = { client_secret = \"s-1\" }\n"),
				Check: lastUpdate(t, api, connections, map[string]any{
					"authenticationMethod": "providerDefault",
					"credentials":          map[string]any{"tenant_id": "t-1", "client_id": "c-1", "client_secret": "s-1"},
				}),
			},
		},
	})
}

// A custom provider's setup is sent typed and reads back as it was written, its defaults filled in at plan, and one the
// configuration leaves out plans no change although the API answers the default one.
func TestConnectionCustomProviderSetupIsSentReadBackAndCleared(t *testing.T) {
	t.Parallel()
	const custom = "costnative_connection.custom"
	api := fakeapi.New(t)
	connectionFake(api)
	config := func(attrs string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_connection" "custom" {
  deletion_protection = false
  provider_key = "custom"
  name         = "Exports"
%s}
`, attrs)
	}
	mapped := config(`  custom_provider = {
    upload_format = "mappedCsv"
    column_mapping = {
      columns   = { ChargePeriodStart = "Von", BilledCost = "Summe" }
      values    = { BillingCurrency = "EUR", ServiceName = "Hosting", ChargeCategory = "Usage" }
      tags      = ["Kostenstelle"]
      delimiter = ";"
    }
  }
`)
	bare := config(`  custom_provider = {
    upload_format  = "mappedCsv"
    column_mapping = { columns = { ChargePeriodStart = "Von", BilledCost = "Summe" } }
  }
`)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: mapped,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(custom, "custom_provider.column_mapping.date_format", "yyyy-MM-dd"),
					func(*terraform.State) error {
						want := map[string]any{"uploadFormat": "mappedCsv", "columnMapping": map[string]any{
							"columns": map[string]any{"ChargePeriodStart": "Von", "BilledCost": "Summe"},
							"values":  map[string]any{"BillingCurrency": "EUR", "ServiceName": "Hosting", "ChargeCategory": "Usage"},
							"tags":    []any{"Kostenstelle"}, "delimiter": ";", "decimalSeparator": ".", "dateFormat": "yyyy-MM-dd",
							"isPeriodEndInclusive": false, "encoding": "utf-8",
						}}
						if create := api.LastRequest(http.MethodPost, connections); !reflect.DeepEqual(create.Body["customProvider"], want) {
							return fmt.Errorf("create sent %s, want customProvider %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{Config: mapped, PlanOnly: true},
			{Config: bare, ConfigPlanChecks: updatesInPlace(custom)},
			{Config: bare, PlanOnly: true},
			{Config: config(""), Check: lastUpdate(t, api, connections, map[string]any{"customProvider": nil})},
			{Config: config(""), PlanOnly: true},
		},
	})
}
