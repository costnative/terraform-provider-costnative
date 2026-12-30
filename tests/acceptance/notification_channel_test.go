package acceptance

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var channelExists = existsByGet((*costnative.Client).GetNotificationChannel)

func TestAccNotificationChannel_email(t *testing.T) {
	testAccUseAdminKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_notification_channel", channelExists),
		Steps: []resource.TestStep{
			{
				Config: testAccEmailChannelConfig(rName, `"finance@example.com"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_notification_channel.test", "id"),
					resource.TestCheckResourceAttr("costnative_notification_channel.test", "email.recipients.#", "1"),
					resource.TestCheckResourceAttr("costnative_notification_channel.test", "is_enabled", "true"),
				),
			},
			{
				Config: testAccEmailChannelConfig(rName, `"finance@example.com", "cfo@example.com"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_notification_channel.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("costnative_notification_channel.test", "email.recipients.#", "2"),
			},
		},
	})
}

func TestAccNotificationChannel_webhookSecretRemoved(t *testing.T) {
	testAccUseAdminKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")
	// The form the API takes, built here: a secret scanner reports one written out.
	secret := "whsec_" + base64.StdEncoding.EncodeToString([]byte("acceptance-suite-signing"))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_notification_channel", channelExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWebhookChannelConfig(rName, fmt.Sprintf("signing_secret = %q", secret)),
				Check:  resource.TestCheckResourceAttr("costnative_notification_channel.test", "webhook.url", "https://hooks.mine.example/hook"),
			},
			{
				Config: testAccWebhookChannelConfig(rName, ""),
				Check:  testAccCheckChannelHasNoSecret("costnative_notification_channel.test"),
			},
			{
				Config:   testAccWebhookChannelConfig(rName, ""),
				PlanOnly: true,
			},
		},
	})
}

// generatedWebhookSecret is the form the API generates a webhook's signing secret in: whsec_ and
// 32 random bytes in padded standard base64, which a Standard Webhooks library decodes to its key.
var generatedWebhookSecret = regexp.MustCompile(`^whsec_[A-Za-z0-9+/]{43}=$`)

// A webhook created without a secret is signed with one the API generated, which the provider keeps
// in state from the create's one answer and through an update that leaves the secret out.
func TestAccNotificationChannel_webhookGeneratedSecret(t *testing.T) {
	testAccUseAdminKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_notification_channel", channelExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWebhookChannelConfig(rName, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("costnative_notification_channel.test", "generated_signing_secret", generatedWebhookSecret),
					resource.TestCheckResourceAttr("costnative_notification_channel.test", "webhook.url", "https://hooks.mine.example/hook"),
				),
			},
			{
				Config: testAccWebhookChannelConfig(rName+"-renamed", ""),
				Check:  resource.TestMatchResourceAttr("costnative_notification_channel.test", "generated_signing_secret", generatedWebhookSecret),
			},
			{
				Config:   testAccWebhookChannelConfig(rName+"-renamed", ""),
				PlanOnly: true,
			},
		},
	})
}

// testAccCheckChannelHasNoSecret reads the channel back through the API, which never answers the secret
// but says whether there is one.
func testAccCheckChannelHasNoSecret(address string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		id := s.RootModule().Resources[address].Primary.ID
		channel, err := testAccClient().GetNotificationChannel(context.Background(), id)
		if err != nil {
			return err
		}
		if channel.Webhook == nil || channel.Webhook.HasSigningSecret {
			return fmt.Errorf("channel %s webhook = %+v, want one without a signing secret", id, channel.Webhook)
		}
		return nil
	}
}

func testAccWebhookChannelConfig(name, secret string) string {
	return fmt.Sprintf(`
resource "costnative_notification_channel" "test" {
  name = %q
  webhook = {
    url = "https://hooks.mine.example/hook"
    %s
  }
}
`, name, secret)
}

func testAccEmailChannelConfig(name, recipients string) string {
	return fmt.Sprintf(`
resource "costnative_notification_channel" "test" {
  name = %q
  email = {
    recipients = [%s]
  }
}
`, name, recipients)
}
