package datasources_test

import (
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestConnectionsDataSourceListsEveryPage(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeConnectionPages(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_connections" "all" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.#", "2"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.id", awsConnection),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.provider_key", "aws"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.name", "AWS prod"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.description", "Management account"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.status", "active"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.sync_interval_minutes", "1440"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.is_automatic_sync_enabled", "true"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.last_sync_at", "2026-10-09T03:00:00Z"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.last_sync_status", "failed"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.last_sync_failure_reason", "throttled"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.0.created_at", "2026-09-01T08:30:00Z"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.1.id", gcpConnection),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.1.status", "pending"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.1.sync_interval_minutes", "10080"),
				resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.1.is_automatic_sync_enabled", "false"),
				resource.TestCheckNoResourceAttr("data.costnative_connections.all", "connections.1.description"),
				resource.TestCheckNoResourceAttr("data.costnative_connections.all", "connections.1.last_sync_at"),
				resource.TestCheckNoResourceAttr("data.costnative_connections.all", "connections.1.last_sync_status"),
				sentQuery(api, "/v1/connections", url.Values{"limit": {"100"}}),
			),
		}},
	})
}

func TestConnectionsDataSourceIsEmptyWithoutProviders(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/connections", func(fakeapi.Request) fakeapi.Response { return page("/v1/connections", "") })

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_connections" "all" {}`,
			Check:  resource.TestCheckResourceAttr("data.costnative_connections.all", "connections.#", "0"),
		}},
	})
}

func TestConnectionsDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/connections", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusForbidden, "forbidden", "token lacks providers:read")
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock() + `data "costnative_connections" "all" {}`,
			ExpectError: regexp.MustCompile(`Failed to list connections(.|\n)*token\s+lacks\s+providers:read`),
		}},
	})
}
