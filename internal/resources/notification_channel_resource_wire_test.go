package resources_test

import (
	"fmt"
	"maps"
	"net/http"
	neturl "net/url"
	"reflect"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	channels  = "/v1/notification-channels"
	aChannel  = "costnative_notification_channel.a"
	slackHook = "https://hooks.slack.com/services/T000/B000/do-not-echo"
	// Two secrets in the form the API takes, joined so that no scanner takes them for real ones.
	ownSecret     = "whsec_" + "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	rotatedSecret = "whsec_" + "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"
	webhookURL    = "https://hooks.example.com/costnative"
)

// channelFake serves /v1/notification-channels the way the API does. A channel has the settings of its one
// kind, the others answered as null, and an address and a signing secret are never answered: a Slack,
// Teams or webhook channel answers the host of its address, and a webhook whether it has a secret. A
// webhook created without a secret is given one, which only the create's answer carries as
// webhook.signingSecret. A Slack channel stored without an address was added with Add to Slack: the API only reads
// it, and answers its workspace and channel in Slack instead of a host. An update changes the settings it names and keeps the rest, and null empties one.
func channelFake(api *fakeapi.Server) { channelCollection(api, false) }

// replayingChannelFake answers every create as the API answers a retried one under the same
// Idempotency-Key: marked Idempotent-Replayed and without the signing secret.
func replayingChannelFake(api *fakeapi.Server) { channelCollection(api, true) }

var channelKinds = []string{"email", "slack", "teams", "webhook"}

func channelCollection(api *fakeapi.Server, replay bool) {
	generated := 0
	answered := func(obj map[string]any) any {
		view := maps.Clone(obj)
		delete(view, "generatedSecret")
		if _, ok := view["isEnabled"]; !ok {
			view["isEnabled"] = true
		}
		slack, isSlack := obj["slack"].(map[string]any)
		view["isReadOnly"] = isSlack && slack["webhookUrl"] == nil
		for _, kind := range channelKinds {
			settings, _ := obj[kind].(map[string]any)
			switch {
			case settings == nil:
				view[kind] = nil
			case kind == "email":
				view[kind] = map[string]any{"recipients": settings["recipients"]}
			case kind == "webhook":
				events := settings["eventTypes"]
				if events == nil {
					events = []any{}
				}
				view[kind] = map[string]any{"urlHost": hostOf(settings["url"]), "eventTypes": events,
					"hasSigningSecret": settings["signingSecret"] != nil}
			case kind == "slack":
				var host any
				if settings["webhookUrl"] != nil {
					host = hostOf(settings["webhookUrl"])
				}
				view[kind] = map[string]any{"urlHost": host, "workspaceName": settings["workspaceName"],
					"channelName": settings["channelName"]}
			default:
				view[kind] = map[string]any{"urlHost": hostOf(settings["webhookUrl"])}
			}
		}
		return view
	}
	api.Collection(channels, fakeapi.Collection{
		IDPrefix:  "app_",
		Versioned: true,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{"name": body["name"], "createdAt": "2026-10-01T09:30:00Z", "updatedAt": nil}
			for _, kind := range channelKinds {
				settings, ok := body[kind].(map[string]any)
				if !ok {
					continue
				}
				settings = maps.Clone(settings)
				obj["channelType"], obj[kind] = kind, settings
				if kind == "webhook" && settings["signingSecret"] == nil {
					generated++
					settings["signingSecret"] = fmt.Sprintf("whsec_generated_%d", generated)
					obj["generatedSecret"] = settings["signingSecret"]
				}
			}
			return obj
		},
		Created: func(obj map[string]any) fakeapi.Response {
			view := answered(obj).(map[string]any)
			if replay {
				return fakeapi.Response{Body: view, Header: http.Header{"Idempotent-Replayed": []string{"true"}}}
			}
			if secret, ok := obj["generatedSecret"]; ok {
				view["webhook"].(map[string]any)["signingSecret"] = secret
			}
			return fakeapi.JSON(view)
		},
		View: answered,
	})
}

// hostOf is all the API answers of an address.
func hostOf(address any) string {
	u, err := neturl.Parse(fmt.Sprint(address))
	if err != nil {
		return ""
	}
	return u.Host
}

// channelConfig is a channel named name whose kind is block, such as slack = { webhook_url = "..." }.
func channelConfig(api *fakeapi.Server, name, block string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_notification_channel" "a" {
  name = %q
  %s
}
`, name, block)
}

func slackBlock(url string) string { return fmt.Sprintf("slack = { webhook_url = %q }", url) }

func webhookBlock(attrs string) string {
	return fmt.Sprintf("webhook = {\n    url = %q\n%s  }", webhookURL, attrs)
}

// storedChannel puts a channel made in the console into the fake.
func storedChannel(api *fakeapi.Server, id, kind string, settings map[string]any) {
	api.Put(channels, id, map[string]any{
		"channelType": kind, "name": "Ops", kind: settings, "createdAt": "2026-10-01T09:30:00Z", "updatedAt": nil,
	})
}

// Each kind is created from its own block as the API takes it, reads back without a change, and sends
// only the name when only that changes.
func TestNotificationChannelOfEachKindSendsTheContractShape(t *testing.T) {
	t.Parallel()
	const secret = ownSecret
	for kind, c := range map[string]struct {
		block    string
		settings map[string]any
	}{
		"email": {`email = { recipients = ["finance@example.com", "cfo@example.com"] }`,
			map[string]any{"recipients": []any{"cfo@example.com", "finance@example.com"}}},
		"slack": {slackBlock(slackHook), map[string]any{"webhookUrl": slackHook}},
		"teams": {`teams = { webhook_url = "https://example.webhook.office.com/x" }`,
			map[string]any{"webhookUrl": "https://example.webhook.office.com/x"}},
		"webhook": {webhookBlock("    signing_secret = \"" + secret + "\"\n    event_types = [\"cost_alert\", \"anomaly\"]\n"),
			map[string]any{"url": webhookURL, "signingSecret": secret, "eventTypes": []any{"anomaly", "cost_alert"}}},
	} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			channelFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: channelConfig(api, "Ops", c.block),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestMatchResourceAttr(aChannel, "id", regexp.MustCompile(`^app_.{22}$`)),
							resource.TestCheckResourceAttr(aChannel, "created_at", "2026-10-01T09:30:00Z"),
							resource.TestCheckResourceAttr(aChannel, "is_enabled", "true"),
							resource.TestCheckNoResourceAttr(aChannel, "generated_signing_secret"),
							func(*terraform.State) error {
								want := map[string]any{"name": "Ops", kind: c.settings}
								if create := api.LastRequest(http.MethodPost, channels); !reflect.DeepEqual(create.Body, want) {
									return fmt.Errorf("create sent %s, want %v", create.Raw, want)
								}
								return nil
							},
						),
					},
					// A refresh reads no address and no secret, which must not plan a change the configuration did not
					// make.
					{Config: channelConfig(api, "Ops", c.block), PlanOnly: true},
					{
						Config: channelConfig(api, "Ops alerts", c.block),
						Check:  lastUpdate(t, api, channels, map[string]any{"name": "Ops alerts"}),
					},
				},
				CheckDestroy: func(*terraform.State) error {
					if ids := api.IDs(channels); len(ids) != 0 {
						return fmt.Errorf("channels left after destroy: %v", ids)
					}
					return nil
				},
			})
		})
	}
}

func TestNotificationChannelNeedsExactlyOneKind(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	both := slackBlock(slackHook) + "\n  email = { recipients = [\"ops@example.com\"] }"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: channelConfig(api, "Ops", ""), PlanOnly: true, ExpectError: regexp.MustCompile(prose("Exactly one of these attributes must be configured"))},
			{Config: channelConfig(api, "Ops", both), PlanOnly: true, ExpectError: regexp.MustCompile(prose("Exactly one of these attributes must be configured"))},
		},
	})
}

// The API has no way to turn a Slack channel into an email one, so another block makes another channel.
func TestNotificationChannelOfAnotherKindIsReplaced(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: channelConfig(api, "Ops", slackBlock(slackHook))},
			{
				Config: channelConfig(api, "Ops", webhookBlock("")),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(aChannel, plancheck.ResourceActionReplace),
				}},
				Check: resource.TestCheckResourceAttr(aChannel, "generated_signing_secret", "whsec_generated_1"),
			},
			{
				Config: channelConfig(api, "Ops", slackBlock(slackHook)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(aChannel, "webhook"),
					resource.TestCheckNoResourceAttr(aChannel, "generated_signing_secret"),
				),
			},
		},
	})
}

func TestNotificationChannelRefusesRecipientsTheAPIRefuses(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ recipients, refusal string }{
		"none":            {`[]`, "set must contain at least 1 elements and at most 25 elements"},
		"two in one":      {`["a@example.com, b@example.com"]`, "must be one email address"},
		"no address":      {`["finance"]`, "must be one email address"},
		"one in two ways": {`["a@example.com", "A@example.com"]`, "A@example.com"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			channelFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:   channelConfig(api, "Ops", "email = { recipients = "+c.recipients+" }"),
					PlanOnly: true, ExpectError: regexp.MustCompile(prose(c.refusal)),
				}},
			})
		})
	}
}

// Recipients and events read back, so one added in the console shows as drift and the apply takes it out.
func TestNotificationChannelRecipientsAndEventsChangedInTheConsoleAreSetBack(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		block, kind    string
		edited, wanted []any
	}{
		"recipients": {`email = { recipients = ["a@example.com"] }`, "email", []any{"a@example.com", "b@example.com"},
			[]any{"a@example.com"}},
		"eventTypes": {webhookBlock("    event_types = [\"anomaly\"]\n"), "webhook", []any{"anomaly", "budget_alert"}, []any{"anomaly"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			channelFake(api)
			config := channelConfig(api, "Ops", c.block)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: config},
					{
						PreConfig: func() {
							api.Update(channels, onlyID(t, api, channels), func(obj map[string]any) {
								obj[c.kind].(map[string]any)[name] = c.edited
							})
						},
						Config:           config,
						ConfigPlanChecks: updatesInPlace(aChannel),
						Check:            lastUpdate(t, api, channels, map[string]any{c.kind: map[string]any{name: c.wanted}}),
					},
					{Config: config, PlanOnly: true},
				},
			})
		})
	}
}

func TestNotificationChannelEventsRemovedAreReset(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	testRemoval(t, removal{
		with:    channelConfig(api, "Ops", webhookBlock("    event_types = [\"anomaly\"]\n")),
		without: channelConfig(api, "Ops", webhookBlock("")),
		reset:   lastUpdate(t, api, channels, map[string]any{"webhook": map[string]any{"eventTypes": []any{}}}),
	})
}

// Signing turned off in the console shows as drift while the configuration names a secret, and the apply
// sends it again. A generated one that is gone leaves state, since it signs nothing any more.
func TestNotificationChannelSigningTurnedOffInTheConsole(t *testing.T) {
	t.Parallel()
	turnOff := func(t *testing.T, api *fakeapi.Server) func() {
		return func() {
			api.Update(channels, onlyID(t, api, channels), func(obj map[string]any) {
				obj["webhook"].(map[string]any)["signingSecret"] = nil
			})
		}
	}

	t.Run("a configured secret", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		channelFake(api)
		config := channelConfig(api, "Ops", webhookBlock("    signing_secret = \""+ownSecret+"\"\n"))
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: config},
				{
					PreConfig: turnOff(t, api), Config: config, ConfigPlanChecks: updatesInPlace(aChannel),
					Check: lastUpdate(t, api, channels, map[string]any{"webhook": map[string]any{"signingSecret": ownSecret}}),
				},
			},
		})
	})

	t.Run("a generated secret", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		channelFake(api)
		config := channelConfig(api, "Ops", webhookBlock(""))
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: config},
				{
					PreConfig: turnOff(t, api), RefreshState: true,
					Check: resource.TestCheckNoResourceAttr(aChannel, "generated_signing_secret"),
				},
				{Config: config, PlanOnly: true},
			},
		})
	})
}

// A webhook created without a secret keeps the one the API generated and answered once: an update that
// leaves the secret out keeps it, in state and on the server, and nothing plans a change.
func TestNotificationChannelKeepsTheGeneratedSigningSecret(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	kept := resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr(aChannel, "generated_signing_secret", "whsec_generated_1"),
		storedField(t, api, channels, "webhook.signingSecret", "whsec_generated_1"),
	)
	moved := channelConfig(api, "Ops", `webhook = { url = "https://hooks.example.com/after" }`)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: channelConfig(api, "Ops", webhookBlock("")), Check: kept},
			{
				Config: moved,
				Check: resource.ComposeAggregateTestCheckFunc(kept,
					lastUpdate(t, api, channels, map[string]any{"webhook": map[string]any{"url": "https://hooks.example.com/after"}})),
			},
			{Config: moved, PlanOnly: true},
		},
	})
}

// A secret the configuration names takes the generated one's place. Removing it turns signing off, which
// the API reads from an explicit null because it keeps a secret left out. Neither leaves a generated
// secret in state that no longer signs anything.
func TestNotificationChannelSigningSecretNamedRotatedAndRemoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	named := func(secret string) string {
		return channelConfig(api, "Ops", webhookBlock(fmt.Sprintf("    signing_secret = %q\n", secret)))
	}
	sent := func(secret any) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			lastUpdate(t, api, channels, map[string]any{"webhook": map[string]any{"signingSecret": secret}}),
			storedField(t, api, channels, "webhook.signingSecret", secret),
			resource.TestCheckNoResourceAttr(aChannel, "generated_signing_secret"),
		)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: channelConfig(api, "Ops", webhookBlock("")),
				Check:  resource.TestCheckResourceAttr(aChannel, "generated_signing_secret", "whsec_generated_1"),
			},
			{Config: named(ownSecret), Check: sent(ownSecret)},
			{Config: named(rotatedSecret), Check: sent(rotatedSecret)},
			{Config: channelConfig(api, "Ops", webhookBlock("")), Check: sent(nil)},
			{Config: channelConfig(api, "Ops", webhookBlock("")), PlanOnly: true},
		},
	})
}

// A create the client retried can be answered by the API's replay of the first attempt, which leaves the
// generated secret out. The webhook then signs with a secret nobody can read, so the apply fails and
// keeps the channel tainted for replacement; a configuration naming its own secret needs nothing from
// the answer.
func TestNotificationChannelCreateAnsweredByAReplayAsksForAnOwnSecret(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	replayingChannelFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      channelConfig(api, "Ops", webhookBlock("")),
				ExpectError: regexp.MustCompile(`(?s)Signing secret not returned.*replay.*signing_secret`),
			},
			{
				Config: channelConfig(api, "Ops", webhookBlock("    signing_secret = \""+ownSecret+"\"\n")),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(aChannel, plancheck.ResourceActionDestroyBeforeCreate),
				}},
				Check: storedField(t, api, channels, "webhook.signingSecret", ownSecret),
			},
			{Config: channelConfig(api, "Ops", slackBlock(slackHook))},
		},
	})
}

// An import knows the kind but not the address, so the next apply sends the configuration's in place. It
// says nothing of a signing secret, so a webhook keeps signing with the one it has.
func TestNotificationChannelIsImportedByItsID(t *testing.T) {
	t.Parallel()
	const id = "app_0000000000000000000042"
	for kind, c := range map[string]struct {
		block, address string
		stored, sent   map[string]any
	}{
		"slack": {slackBlock(slackHook), "slack.webhook_url",
			map[string]any{"webhookUrl": "https://hooks.slack.com/before"}, map[string]any{"webhookUrl": slackHook}},
		"webhook": {webhookBlock(""), "webhook.url",
			map[string]any{"url": "https://hooks.example.com/before", "signingSecret": ownSecret}, map[string]any{"url": webhookURL}},
	} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			channelFake(api)
			storedChannel(api, id, kind, c.stored)
			config := channelConfig(api, "Ops", c.block)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						ResourceName: aChannel, Config: config, ImportState: true, ImportStateId: id, ImportStatePersist: true,
						ImportStateCheck: func(states []*terraform.InstanceState) error {
							if len(states) != 1 || states[0].Attributes[c.address] != "" {
								return fmt.Errorf("imported %v, want no %s", states, c.address)
							}
							return nil
						},
					},
					{
						Config: config, ConfigPlanChecks: updatesInPlace(aChannel),
						Check: resource.ComposeAggregateTestCheckFunc(
							lastUpdate(t, api, channels, map[string]any{kind: c.sent}),
							storedField(t, api, channels, kind+".signingSecret", c.stored["signingSecret"]),
						),
					},
					{Config: config, PlanOnly: true},
				},
			})
		})
	}
}

// An email channel reads back whole, so importing one plans nothing.
func TestNotificationChannelEmailImportPlansNothing(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	const id = "app_0000000000000000000042"
	storedChannel(api, id, "email", map[string]any{"recipients": []any{"a@example.com", "b@example.com"}})
	config := channelConfig(api, "Ops", `email = { recipients = ["b@example.com", "a@example.com"] }`)
	testImport(t, imported{address: aChannel, config: config, id: id})
	testImportRefused(t, aChannel, config, "ops", "app_...")
}

// Whether a channel delivers is only read, so one that stopped shows it and plans nothing.
func TestNotificationChannelReportsWhetherItDelivers(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	config := channelConfig(api, "Ops", slackBlock(slackHook))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config, Check: resource.TestCheckResourceAttr(aChannel, "is_enabled", "true")},
			{
				PreConfig: func() {
					api.Update(channels, onlyID(t, api, channels), func(obj map[string]any) { obj["isEnabled"] = false })
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(aChannel, plancheck.ResourceActionNoop),
				}},
				Check: resource.TestCheckResourceAttr(aChannel, "is_enabled", "false"),
			},
		},
	})
}

// The API refuses every update and delete of a channel added with Add to Slack, so its import is refused
// before Terraform holds a resource it can neither change nor destroy.
func TestNotificationChannelAddedToSlackIsNotImported(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	const id = "app_0000000000000000000042"
	storedChannel(api, id, "slack", map[string]any{"workspaceName": "Example", "channelName": "#finops"})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			ResourceName: aChannel, Config: channelConfig(api, "Ops", slackBlock(slackHook)),
			ImportState: true, ImportStateId: id,
			ExpectError: regexp.MustCompile(`(?s)managed in Slack.*Add\s+to\s+Slack.*data\s+source`),
		}},
	})
}

func TestNotificationChannelDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	config := channelConfig(api, "Ops", slackBlock(slackHook))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig:          func() { api.Remove(channels, onlyID(t, api, channels)) },
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestNotificationChannelAPIErrorsBecomeDiagnostics(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	api.FailNext(http.MethodPost, channels, fakeapi.Problem(http.StatusBadRequest, "Validation", "the webhook address is private"))
	config := channelConfig(api, "Ops", slackBlock(slackHook))
	fail := func(method, detail string) func() {
		return func() {
			api.FailNext(method, channels+"/"+onlyID(t, api, channels), fakeapi.Problem(http.StatusBadRequest, "Validation", detail))
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config, ExpectError: regexp.MustCompile(`Failed to create notification channel(.|\n)*private`)},
			{Config: config},
			{
				PreConfig:   fail(http.MethodPatch, "the name is taken"),
				Config:      channelConfig(api, "Ops renamed", slackBlock(slackHook)),
				ExpectError: regexp.MustCompile(`Failed to update notification channel(.|\n)*taken`),
			},
			{
				PreConfig:   fail(http.MethodGet, "Channels are being moved"),
				Config:      config,
				ExpectError: regexp.MustCompile(`Failed to read notification channel(.|\n)*being\s+moved`),
			},
			{
				PreConfig:   fail(http.MethodDelete, "Cannot delete a channel that budgets use"),
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete notification channel(.|\n)*budgets\s+use`),
			},
		},
	})
}

func TestNotificationChannelCapabilityRefusalNamesTheCapability(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	channelFake(api)
	collection := func() string { return channels }
	channel := func() string { return channels + "/" + onlyID(t, api, channels) }
	config := channelConfig(api, "Ops", slackBlock(slackHook))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: refuseNext(api, http.MethodPost, collection, costnative.APITokenCapabilityCreateNotificationChannel),
				Config:    config,
				ExpectError: lacksCapability("Failed to create notification channel",
					costnative.APITokenCapabilityCreateNotificationChannel),
			},
			{Config: config},
			{
				PreConfig: refuseNext(api, http.MethodPatch, channel, costnative.APITokenCapabilityUpdateNotificationChannel),
				Config:    channelConfig(api, "Ops EU", slackBlock(slackHook)),
				ExpectError: lacksCapability("Failed to update notification channel",
					costnative.APITokenCapabilityUpdateNotificationChannel),
			},
			{
				PreConfig: refuseNext(api, http.MethodDelete, channel, costnative.APITokenCapabilityDeleteNotificationChannel),
				Config:    config,
				Destroy:   true,
				ExpectError: lacksCapability("Failed to delete notification channel",
					costnative.APITokenCapabilityDeleteNotificationChannel),
			},
		},
	})
}
