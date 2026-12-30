package datasources_test

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const (
	awsConnection = "prv_0000000000000000000001"
	gcpConnection = "prv_0000000000000000000002"
)

// syncedConnectionJSON is a connection that has synced, with every optional field the response carries.
func syncedConnectionJSON() map[string]any {
	return map[string]any{
		"id":                     awsConnection,
		"category":               "cloud",
		"provider":               "aws",
		"name":                   "AWS prod",
		"description":            "Management account",
		"accountId":              "111111111111",
		"status":                 "active",
		"lastSyncAt":             "2026-10-09T03:00:00Z",
		"lastSyncStatus":         "failed",
		"lastSyncFailureReason":  "throttled",
		"nextSyncAt":             "2026-10-10T03:00:00Z",
		"syncIntervalMinutes":    1440,
		"isAutomaticSyncEnabled": true,
		"settings":               map[string]any{"export_bucket": "cur-exports"},
		"createdAt":              "2026-09-01T08:30:00Z",
		"updatedAt":              "2026-10-09T03:05:00Z",
	}
}

// newConnectionJSON is a connection that has not synced yet: the optional fields are absent.
func newConnectionJSON() map[string]any {
	return map[string]any{
		"id":                     gcpConnection,
		"category":               "cloud",
		"provider":               "gcp",
		"name":                   "GCP billing",
		"status":                 "pending",
		"syncIntervalMinutes":    10080,
		"isAutomaticSyncEnabled": false,
		"settings":               map[string]any{},
		"createdAt":              "2026-10-08T10:00:00Z",
	}
}

func fakeConnectionPages(api *fakeapi.Server) {
	api.Handle("GET /v1/connections", func(r fakeapi.Request) fakeapi.Response {
		if r.Query.Get("page") == "2" {
			return page("/v1/connections", "", newConnectionJSON())
		}
		return page("/v1/connections", "/v1/connections?page=2&limit=100", syncedConnectionJSON())
	})
}

func TestConnectionDataSourceReadsByID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/connections/"+awsConnection, func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(syncedConnectionJSON())
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + fmt.Sprintf(`
data "costnative_connection" "p" {
  id = %q
}
`, awsConnection),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_connection.p", "provider_key", "aws"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "name", "AWS prod"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "description", "Management account"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "account_id", "111111111111"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "status", "active"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "settings.export_bucket", "cur-exports"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "sync_interval_minutes", "1440"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "is_automatic_sync_enabled", "true"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "last_sync_at", "2026-10-09T03:00:00Z"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "last_sync_status", "failed"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "last_sync_failure_reason", "throttled"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "next_sync_at", "2026-10-10T03:00:00Z"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "created_at", "2026-09-01T08:30:00Z"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "updated_at", "2026-10-09T03:05:00Z"),
			),
		}},
	})
}

// A name is looked up across every page, and a connection that has never synced reads with its sync
// fields null, not as zero timestamps.
func TestConnectionDataSourceFindsANameOnALaterPage(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeConnectionPages(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_connection" "p" {
  name = "GCP billing"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_connection.p", "id", gcpConnection),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "provider_key", "gcp"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "status", "pending"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "sync_interval_minutes", "10080"),
				resource.TestCheckResourceAttr("data.costnative_connection.p", "is_automatic_sync_enabled", "false"),
				resource.TestCheckNoResourceAttr("data.costnative_connection.p", "description"),
				resource.TestCheckNoResourceAttr("data.costnative_connection.p", "last_sync_at"),
				resource.TestCheckNoResourceAttr("data.costnative_connection.p", "last_sync_status"),
				resource.TestCheckNoResourceAttr("data.costnative_connection.p", "last_sync_failure_reason"),
				resource.TestCheckNoResourceAttr("data.costnative_connection.p", "next_sync_at"),
				resource.TestCheckNoResourceAttr("data.costnative_connection.p", "updated_at"),
				sentQuery(api, "/v1/connections", url.Values{"limit": {"100"}}),
			),
		}},
	})
}

func TestConnectionDataSourceRefusesBadLookups(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		body string
		want string
	}{
		"unknown name":        {`name = "Azure"`, `No connection is named "Azure"`},
		"neither id nor name": {``, `Exactly one of these attributes must be configured`},
		"both":                {"id = \"" + awsConnection + "\"\n  name = \"AWS prod\"", `Exactly one of these attributes must be configured`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeConnectionPages(api)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + "data \"costnative_connection\" \"p\" {\n  " + tc.body + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}

// A connection made without a name is named after its provider, so one can match several connections. Taking the first would bind whichever account the listing happens to return first.
func TestConnectionDataSourceRefusesANameSeveralConnectionsShare(t *testing.T) {
	t.Parallel()
	const secondAWS = "prv_0000000000000000000003"
	aws := func(id, accountID string) map[string]any {
		p := map[string]any{
			"id": id, "category": "cloud", "provider": "aws", "name": "Amazon Web Services", "status": "active",
			"syncIntervalMinutes": 1440, "createdAt": "2026-09-01T08:30:00Z",
		}
		if accountID != "" {
			p["accountId"] = accountID
		}
		return p
	}
	// Terraform wraps the message, so a space in it may arrive as a line break.
	listed := func(id, accountID string) string {
		return id + `\s+\(account\s+` + accountID + `\)`
	}
	for name, tc := range map[string]struct {
		pages [][]map[string]any
		want  string
	}{
		"on one page": {
			[][]map[string]any{{aws(awsConnection, "111111111111"), aws(secondAWS, "222222222222")}},
			listed(awsConnection, "111111111111") + `,\s+` + listed(secondAWS, "222222222222"),
		},
		"across pages": {
			[][]map[string]any{{aws(awsConnection, "111111111111")}, {newConnectionJSON(), aws(secondAWS, "222222222222")}},
			listed(awsConnection, "111111111111") + `,\s+` + listed(secondAWS, "222222222222"),
		},
		"no account": {
			[][]map[string]any{{aws(awsConnection, ""), aws(secondAWS, "")}},
			awsConnection + `,\s+` + secondAWS + `\.`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("GET /v1/connections", func(r fakeapi.Request) fakeapi.Response {
				if len(tc.pages) == 2 && r.Query.Get("page") == "2" {
					return page("/v1/connections", "", tc.pages[1]...)
				}
				next := ""
				if len(tc.pages) == 2 {
					next = "/v1/connections?page=2&limit=100"
				}
				return page("/v1/connections", next, tc.pages[0]...)
			})

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + "data \"costnative_connection\" \"p\" {\n  name = \"Amazon Web Services\"\n}\n",
					ExpectError: regexp.MustCompile(`2\s+connections\s+are\s+named\s+"Amazon\s+Web\s+Services":\s+` + tc.want + `(.|\n)*Set\s+id`),
				}},
			})
		})
	}
}

func TestConnectionDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		body string
		path string
		resp fakeapi.Response
		want string
	}{
		"missing ID": {
			fmt.Sprintf("id = %q", awsConnection), "/v1/connections/" + awsConnection, fakeapi.NotFound(),
			`Failed to read connection(.|\n)*does not exist`,
		},
		"listing forbidden": {
			`name = "AWS prod"`, "/v1/connections",
			fakeapi.Problem(http.StatusForbidden, "forbidden", "token lacks viewConnections"),
			`Failed to list connections(.|\n)*token lacks viewConnections`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("GET "+tc.path, func(fakeapi.Request) fakeapi.Response { return tc.resp })

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + "data \"costnative_connection\" \"p\" {\n  " + tc.body + "\n}\n",
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}
