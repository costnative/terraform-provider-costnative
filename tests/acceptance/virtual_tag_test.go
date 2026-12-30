package acceptance

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var virtualTagExists = existsByGet((*costnative.Client).GetVirtualTag)

// The limits in virtual_tag_resource.go are a hand copy of the API's, so a real create and update is
// what would catch the two drifting apart.
func TestAccVirtualTag_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_virtual_tag", virtualTagExists),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualTagConfig(rName, "unowned", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_virtual_tag.test", "id"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "key", "team"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "provider_tag_keys.#", "2"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "rules.#", "1"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "rules.0.value", "platform"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "default_value", "unowned"),
					testAccRemember("costnative_virtual_tag.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_virtual_tag.test"),
			{
				Config: testAccVirtualTagConfig(rName, "unassigned", testAccVirtualTagDataRule),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_virtual_tag.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "default_value", "unassigned"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "rules.#", "2"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "rules.1.value", "data"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, virtualTagExists),
			},
			testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_virtual_tag", `  key                = "team"
  provider_tag_keys = ["team", "Team"]
  rules = [{
    value  = "platform"
    filter = jsonencode([{ field = "serviceName", operator = "in", values = ["Amazon EKS", "Amazon EC2"] }])
  }]
`),
		},
	})
}

// A tag whose rule reads another virtual tag is created against the API, which checks the read
// tag is in the workspace and reads none itself, and imports planning nothing.
func TestAccVirtualTag_readsAnother(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_virtual_tag", virtualTagExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceFixture(rName) + `
resource "costnative_virtual_tag" "environment" {
  workspace_id      = costnative_workspace.fixture.id
  key               = "environment"
  provider_tag_keys = ["env"]
}

resource "costnative_virtual_tag" "tier" {
  workspace_id = costnative_workspace.fixture.id
  key          = "tier"

  rules = [{
    value = "critical"
    filter = jsonencode([{
      field = "virtualTag", operator = "in", values = ["production"], tagKey = costnative_virtual_tag.environment.id
    }])
  }]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_virtual_tag.tier", "rules.#", "1"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.tier", "rules.0.value", "critical"),
				),
			},
			testAccImportPlansNothing("costnative_virtual_tag.tier"),
		},
	})
}

// Every count and length here sits at the limit the provider or the API holds, so an API that lowers
// one refuses an apply the provider's plan let through. One clause a rule keeps the 50 rules within
// the clauses a virtual tag takes.
func TestAccVirtualTag_atTheLimits(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	key := testAccDistinctValues("team", 1, 128)[0]
	collapsed := testAccDistinctValues("owner", 10, 142)
	values := testAccDistinctValues("value", 50, 256)
	defaultValue := testAccDistinctValues("unowned", 1, 256)[0]
	// 1,000 UTF-16 code units in 1,986 bytes, so a provider or API counting bytes refuses it, with the
	// surrounding spaces the API stores as written.
	description := " owning team " + strings.Repeat("é", 986) + " "

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_virtual_tag", virtualTagExists),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualTagAtTheLimitsConfig(rName, key, description, defaultValue, collapsed, values),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "key", key),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "default_value", defaultValue),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "description", description),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "provider_tag_keys.#", "10"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "rules.#", "50"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "rules.49.value", values[49]),
					testAccCheckVirtualTagSaved("costnative_virtual_tag.test", description, 50, 10),
				),
			},
		},
	})
}

func testAccVirtualTagAtTheLimitsConfig(name, key, description, defaultValue string, collapsed, values []string) string {
	var rules strings.Builder
	for i, value := range values {
		fmt.Fprintf(&rules, `
    {
      value  = %q
      filter = jsonencode([{ field = "serviceName", operator = "in", values = ["service-%02d"] }])
    },
`, value, i)
	}
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_virtual_tag" "test" {
  workspace_id      = costnative_workspace.fixture.id
  key               = %q
  description       = %q
  provider_tag_keys = %s
  rules             = [%s  ]
  default_value     = %q
}
`, key, description, testAccHCLList(collapsed), rules.String(), defaultValue)
}

// testAccCheckVirtualTagSaved reads the virtual tag back through the API, so the description and the
// counts are what it stored, not what the provider kept in state.
func testAccCheckVirtualTagSaved(address, description string, rules, providerTagKeys int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[address].Primary
		tag, err := testAccClient().GetVirtualTag(context.Background(), rs.ID)
		if err != nil {
			return err
		}
		if len(tag.Rules) != rules || len(tag.ProviderTagKeys) != providerTagKeys {
			return fmt.Errorf("virtual tag %s holds %d rules and %d provider tag keys, want %d and %d",
				rs.ID, len(tag.Rules), len(tag.ProviderTagKeys), rules, providerTagKeys)
		}
		if tag.Description == nil {
			return fmt.Errorf("virtual tag %s holds no description, want the %d UTF-16 code units sent",
				rs.ID, len(utf16.Encode([]rune(description))))
		}
		if *tag.Description != description {
			return fmt.Errorf("virtual tag %s holds description %q, want the %d UTF-16 code units sent",
				rs.ID, *tag.Description, len(utf16.Encode([]rune(description))))
		}
		return nil
	}
}

// The API stores a blank description as none, so a configured "" the provider let through would save
// the tag and then fail the apply as an inconsistent result. The direct create pins that
// normalisation, which is the reason the provider refuses a blank description at plan.
func TestAccVirtualTag_blankDescription(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_virtual_tag", virtualTagExists),
		// The refused plan comes first: the post-test destroy runs the last step's configuration,
		// which the refusal would fail.
		Steps: []resource.TestStep{
			{
				Config:      testAccVirtualTagDescriptionConfig(rName, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Attribute\s+description\s+must\s+not\s+be\s+blank`),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckBlankVirtualTagDescriptionStoredAsNone("costnative_workspace.fixture"),
			},
		},
	})
}

func testAccCheckBlankVirtualTagDescriptionStoredAsNone(workspace string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ctx := context.Background()
		workspaceID := s.RootModule().Resources[workspace].Primary.ID
		blank := "  "
		created, err := testAccClient().CreateVirtualTag(ctx, costnative.CreateVirtualTagRequest{
			WorkspaceID:     workspaceID,
			Key:             "team",
			Description:     &blank,
			ProviderTagKeys: &[]string{"team"},
		})
		if err != nil {
			return err
		}
		tag, getErr := testAccClient().GetVirtualTag(ctx, created.ID)
		if err := testAccClient().DeleteVirtualTag(ctx, created.ID); err != nil {
			return err
		}
		if getErr != nil {
			return getErr
		}
		if tag.Description != nil {
			return fmt.Errorf("virtual tag %s holds description %q, want none for a blank one", created.ID, *tag.Description)
		}
		return nil
	}
}

// The API lowercases each value mapping's spelling and keeps one of two that then match, so a case-only
// pair the provider let through would save the tag and then fail the apply as an inconsistent result.
// The direct create pins that de-duplication, which is the reason the provider refuses the pair at plan.
func TestAccVirtualTag_spellingTwice(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_virtual_tag", virtualTagExists),
		// The refused plan comes first: the post-test destroy runs the last step's configuration,
		// which the refusal would fail.
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceFixture(rName) + `
resource "costnative_virtual_tag" "test" {
  workspace_id      = costnative_workspace.fixture.id
  key               = "env"
  provider_tag_keys = ["env"]
  value_mappings    = [{ spellings = ["Prod", "prod"], value = "production" }]
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Duplicate spelling`),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckCaseOnlySpellingsStoredOnce("costnative_workspace.fixture"),
			},
		},
	})
}

func testAccCheckCaseOnlySpellingsStoredOnce(workspace string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ctx := context.Background()
		workspaceID := s.RootModule().Resources[workspace].Primary.ID
		created, err := testAccClient().CreateVirtualTag(ctx, costnative.CreateVirtualTagRequest{
			WorkspaceID:     workspaceID,
			Key:             "env",
			ProviderTagKeys: &[]string{"env"},
			ValueMappings:   &[]costnative.VirtualTagValueMappingRequest{{Spellings: []string{"Prod", "prod"}, Value: "production"}},
		})
		if err != nil {
			return err
		}
		tag, getErr := testAccClient().GetVirtualTag(ctx, created.ID)
		if err := testAccClient().DeleteVirtualTag(ctx, created.ID); err != nil {
			return err
		}
		if getErr != nil {
			return getErr
		}
		if len(tag.ValueMappings) != 1 || !slices.Equal(tag.ValueMappings[0].Spellings, []string{"prod"}) {
			return fmt.Errorf("virtual tag %s holds value mappings %v, want the one spelling prod", created.ID, tag.ValueMappings)
		}
		return nil
	}
}

// An owner is set on a tag created without one, imports planning nothing, and removing owner_user_id
// clears it at the API. The member is the acceptance organization's own, found with the admin token,
// which may list members; the tag itself is the default token's.
func TestAccVirtualTag_owner(t *testing.T) {
	email := testAccRequireEnv(t, "COSTNATIVE_ACC_USER_EMAIL", "the email of a member of the acceptance organization")
	adminToken := testAccRequireEnv(t, "COSTNATIVE_ACC_ADMIN_API_KEY", "an organization token that may list members")
	owner := testAccUserID(t, adminToken, email)
	rName := acctest.RandomWithPrefix("tf-acc-test")
	unowned := testAccVirtualTagConfig(rName, "unowned", "")
	owned := strings.Replace(unowned, "  default_value", fmt.Sprintf("  owner_user_id = %q\n  default_value", owner), 1)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_virtual_tag", virtualTagExists),
		Steps: []resource.TestStep{
			{
				Config: unowned,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_virtual_tag.test", "owner_user_id"),
					testAccCheckVirtualTagOwner("costnative_virtual_tag.test", ""),
				),
			},
			{
				Config: owned,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_virtual_tag.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_virtual_tag.test", "owner_user_id", owner),
					testAccCheckVirtualTagOwner("costnative_virtual_tag.test", owner),
				),
			},
			testAccImportPlansNothing("costnative_virtual_tag.test"),
			{
				Config: unowned,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_virtual_tag.test", "owner_user_id"),
					testAccCheckVirtualTagOwner("costnative_virtual_tag.test", ""),
				),
			},
		},
	})
}

// testAccUserID finds the ID of the organization's member with email, through the given token.
func testAccUserID(t *testing.T, token, email string) string {
	t.Helper()
	var opts []costnative.Option
	if baseURL := os.Getenv("COSTNATIVE_BASE_URL"); baseURL != "" {
		opts = append(opts, costnative.WithBaseURL(baseURL))
	}
	client, err := costnative.New(token, opts...)
	if err != nil {
		t.Fatal(err)
	}
	for u, err := range client.AllUsers(context.Background(), costnative.ListUsersParams{}) {
		if err != nil {
			t.Fatalf("listing members: %v", err)
		}
		if strings.EqualFold(u.Email, email) {
			return u.ID
		}
	}
	t.Fatalf("no member has the email %s", email)
	return ""
}

// testAccCheckVirtualTagOwner reads the tag behind Terraform and wants its owner, none when empty.
func testAccCheckVirtualTagOwner(address, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not in state", address)
		}
		tag, err := testAccClient().GetVirtualTag(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		got := ""
		if tag.OwnerUserID != nil {
			got = *tag.OwnerUserID
		}
		if got != want {
			return fmt.Errorf("virtual tag %s owner = %q, want %q", rs.Primary.ID, got, want)
		}
		return nil
	}
}

func testAccVirtualTagDescriptionConfig(name, description string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_virtual_tag" "test" {
  workspace_id      = costnative_workspace.fixture.id
  key               = "team"
  description       = %q
  provider_tag_keys = ["team", "Team"]
  rules = [{
    value  = "platform"
    filter = jsonencode([{ field = "serviceName", operator = "in", values = ["Amazon EKS"] }])
  }]
}
`, description)
}

const testAccVirtualTagDataRule = `    {
      value  = "data"
      filter = jsonencode([{ field = "tag", tagKey = "app", operator = "startsWith", values = ["warehouse-"] }])
    },
`

func testAccVirtualTagConfig(name, defaultValue, extraRule string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_virtual_tag" "test" {
  workspace_id      = costnative_workspace.fixture.id
  key               = "team"
  description       = "Owning team"
  provider_tag_keys = ["team", "Team"]
  rules = [
    {
      value  = "platform"
      filter = jsonencode([{ field = "serviceName", operator = "in", values = ["Amazon EKS", "Amazon EC2"] }])
    },
%s  ]
  default_value = %q
}
`, extraRule, defaultValue)
}
