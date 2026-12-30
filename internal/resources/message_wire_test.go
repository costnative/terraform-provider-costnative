package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// messageResource is an object whose messages take a note and a member, as a configuration writes it.
type messageResource struct {
	address, path string
	api           *fakeapi.Server
	config        func(name, attrs string) string
	id            func() string
}

// testMessageNoteAndMember sends a note and a member on create, leaves them out of an update that does
// not change them, and empties both once the configuration names none.
func testMessageNoteAndMember(t *testing.T, r messageResource) {
	t.Helper()
	const both = "  message_note   = \"Ask Platform first\"\n  notify_user_id = \"usr_anna\"\n"
	sent := func(method, path string, want map[string]any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			request := r.api.LastRequest(method, path)
			for _, key := range []string{"messageNote", "notifyUserId"} {
				value, named := want[key]
				if got, ok := request.Body[key]; ok != named || got != value {
					return fmt.Errorf("%s sent %s = %v (sent %t), want %v (sent %t): %s", method, key, got, ok, value, named, request.Raw)
				}
			}
			return nil
		}
	}
	updated := func(want map[string]any) resource.TestCheckFunc {
		return func(s *terraform.State) error { return sent(http.MethodPatch, r.path+"/"+r.id(), want)(s) }
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: r.config("Spend", both),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r.address, "message_note", "Ask Platform first"),
					resource.TestCheckResourceAttr(r.address, "notify_user_id", "usr_anna"),
					sent(http.MethodPost, r.path, map[string]any{"messageNote": "Ask Platform first", "notifyUserId": "usr_anna"})),
			},
			{Config: r.config("Renamed", both), Check: updated(map[string]any{})},
			{
				Config: r.config("Renamed", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(r.address, "message_note"),
					resource.TestCheckNoResourceAttr(r.address, "notify_user_id"),
					updated(map[string]any{"messageNote": nil, "notifyUserId": nil})),
			},
			{Config: r.config("Renamed", ""), PlanOnly: true},
			{
				Config:      r.config("Renamed", "  message_note = \""+strings.Repeat("a", 301)+"\"\n"),
				ExpectError: regexp.MustCompile("must be 1 to 300 characters, got 301"),
			},
			// The API trims the note, so a heredoc's trailing newline is no other note.
			{
				Config: r.config("Renamed", "  message_note = <<-EOT\n    Ask Platform first\n  EOT\n"),
				Check:  resource.TestCheckResourceAttr(r.address, "message_note", "Ask Platform first\n"),
			},
			{Config: r.config("Renamed", "  message_note = <<-EOT\n    Ask Platform first\n  EOT\n"), PlanOnly: true},
		},
	})
}
