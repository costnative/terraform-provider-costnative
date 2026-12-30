package resources_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	anomalyChannelSlack = "app_0000000000000000000011"
	anomalyChannelEmail = "app_0000000000000000000012"
)

// Terraform hands a set over sorted, so what is sent is in the order of the IDs whatever order the
// configuration lists them in.
func TestAnomalyChannelsAreSentKeptChangedAndSetBack(t *testing.T) {
	t.Parallel()
	const (
		both     = `  anomaly_channel_ids = ["` + anomalyChannelSlack + `", "` + anomalyChannelEmail + "\"]\n"
		reversed = `  anomaly_channel_ids = ["` + anomalyChannelEmail + `", "` + anomalyChannelSlack + "\"]\n"
		email    = `  anomaly_channel_ids = ["` + anomalyChannelEmail + "\"]\n"
	)
	for name, c := range map[string]struct {
		serve         func(*fakeapi.Server)
		address, path string
		// config is the object with its anomaly_channel_ids line, before and after a change to another
		// argument.
		config func(api *fakeapi.Server, channels string, changed bool) string
	}{
		"segment": {
			serve: segmentFake, address: "costnative_segment.s", path: segmentPath,
			config: func(api *fakeapi.Server, channels string, changed bool) string {
				if changed {
					return segmentConfig(api, "Platform", "Payments", channels)
				}
				return segmentConfig(api, "Platform", "Checkout", channels)
			},
		},
		"team": {
			serve: func(api *fakeapi.Server) { teamFake(api) }, address: aTeam, path: teams,
			config: func(api *fakeapi.Server, channels string, changed bool) string {
				if changed {
					return teamConfigWith(api, "  description = \"Runs card payments\"\n"+channels)
				}
				return teamConfigWith(api, "  description = \"Runs payments\"\n"+channels)
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			c.serve(api)
			stored := func(want ...any) resource.TestCheckFunc {
				return storedField(t, api, c.path, "anomalyChannelIds", want)
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: c.config(api, both, false),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(c.address, "anomaly_channel_ids.#", "2"),
							func(*terraform.State) error {
								create := api.LastRequest(http.MethodPost, c.path)
								want := []any{anomalyChannelSlack, anomalyChannelEmail}
								if got := create.Body["anomalyChannelIds"]; fmt.Sprint(got) != fmt.Sprint(want) {
									return fmt.Errorf("create sent %s, want anomalyChannelIds %v", create.Raw, want)
								}
								return nil
							},
						),
					},
					{ResourceName: c.address, ImportState: true, ImportStateVerify: true},
					{Config: c.config(api, reversed, false), PlanOnly: true},
					{
						// A change elsewhere keeps the stored channels.
						Config: c.config(api, reversed, true),
						Check:  stored(anomalyChannelSlack, anomalyChannelEmail),
					},
					{
						Config: c.config(api, email, true),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(c.address, "anomaly_channel_ids.#", "1"),
							stored(anomalyChannelEmail),
						),
					},
					{
						// A channel added in the console is drift the next apply removes.
						PreConfig: func() {
							api.Update(c.path, onlyID(t, api, c.path), func(obj map[string]any) {
								obj["anomalyChannelIds"] = []any{anomalyChannelEmail, anomalyChannelSlack}
							})
						},
						Config: c.config(api, email, true),
						Check:  stored(anomalyChannelEmail),
					},
				},
			})
		})
	}
}

// An empty set would read back as no attribute. An ID that is no channel's, and more channels than
// the API keeps, are refused before any request.
func TestAnomalyChannelsTheAPIRefusesAreRefusedAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	teamFake(api)
	const tooMany = `[for i in range(21) : format("app_%022d", i)]`
	refusals := map[string]refusedConfig{}
	for channels, want := range map[string]string{
		`[]`:                             "at least 1",
		`["seg_0000000000000000000001"]`: "app_",
		tooMany:                          "at most 20",
	} {
		line := "  anomaly_channel_ids = " + channels + "\n"
		refusals["segment "+want] = refusedConfig{segmentConfig(api, "Platform", "Checkout", line), want}
		refusals["team "+want] = refusedConfig{teamConfigWith(api, line), want}
	}
	refusedAtPlan(t, api, refusals)
}
