package acceptance

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var userIDPattern = regexp.MustCompile(`^usr_[A-Za-z0-9_-]{22}$`)

// A member found by email through costnative_user joins a team of the test's own, changes role,
// becomes and stops being its manager, imports, and leaves when the membership is destroyed.
func TestAccTeamMember_lookedUpByEmail(t *testing.T) {
	testAccUseAdminKey(t)
	email := testAccRequireEnv(t, "COSTNATIVE_ACC_USER_EMAIL", "the email of a member of the acceptance organization")
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_team", teamExists),
		Steps: []resource.TestStep{
			{
				Config: testAccTeamMemberConfig(rName, email, "viewer", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr("data.costnative_user.member", "id", userIDPattern),
					resource.TestCheckResourceAttr("data.costnative_user.member", "status", "active"),
					resource.TestCheckResourceAttr("costnative_team_member.test", "role", "viewer"),
					resource.TestCheckResourceAttr("costnative_team_member.test", "is_team_manager", "false"),
					testAccCheckTeamMember("viewer", true),
					testAccCheckTeamManager(false),
				),
			},
			{
				ResourceName:      "costnative_team_member.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTeamMemberConfig(rName, email, "editor", true),
				Check:  testAccCheckTeamMember("editor", true),
			},
			{
				Config: testAccTeamManagerConfig(rName, email),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_member.test", "is_team_manager", "true"),
					testAccCheckTeamMember("editor", true),
					testAccCheckTeamManager(true),
				),
			},
			{
				ResourceName:      "costnative_team_member.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTeamMemberConfig(rName, email, "editor", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_member.test", "is_team_manager", "false"),
					testAccCheckTeamManager(false),
				),
			},
			{
				Config: testAccTeamMemberConfig(rName, email, "", false),
				Check:  testAccCheckTeamMember("", false),
			},
		},
	})
}

func testAccTeamMemberConfig(name, email, role string, member bool) string {
	config := fmt.Sprintf(`
data "costnative_user" "member" {
  email = %q
}

resource "costnative_team" "test" {
  name = %q
}
`, email, name)
	if member {
		config += fmt.Sprintf(`
resource "costnative_team_member" "test" {
  team_id = costnative_team.test.id
  user_id = data.costnative_user.member.id
  role    = %q
}
`, role)
	}
	return config
}

// testAccTeamManagerConfig is testAccTeamMemberConfig's editor membership, managing the team.
func testAccTeamManagerConfig(name, email string) string {
	return fmt.Sprintf(`
data "costnative_user" "member" {
  email = %q
}

resource "costnative_team" "test" {
  name = %q
}

resource "costnative_team_member" "test" {
  team_id         = costnative_team.test.id
  user_id         = data.costnative_user.member.id
  role            = "editor"
  is_team_manager = true
}
`, email, name)
}

func testAccTeamMembers(teamID string) ([]costnative.TeamMember, error) {
	var members []costnative.TeamMember
	for member, err := range testAccClient().AllTeamMembers(context.Background(), teamID, costnative.ListTeamMembersParams{}) {
		if err != nil {
			return nil, err
		}
		members = append(members, member)
	}
	return members, nil
}

// testAccCheckTeamManager reads the members back through the API and finds the looked-up user managing
// it, or not.
func testAccCheckTeamManager(manages bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		team := s.RootModule().Resources["costnative_team.test"].Primary.ID
		user := s.RootModule().Resources["data.costnative_user.member"].Primary.Attributes["id"]
		members, err := testAccTeamMembers(team)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(members, func(m costnative.TeamMember) bool { return m.UserID == user })
		if i < 0 {
			return fmt.Errorf("team %s has no member %s, want one with isTeamManager = %v", team, user, manages)
		}
		if members[i].IsTeamManager != manages {
			return fmt.Errorf("team %s member %s isTeamManager = %v, want %v", team, user, members[i].IsTeamManager, manages)
		}
		return nil
	}
}

// testAccCheckTeamMember reads the members back through the API and finds the looked-up user at role,
// or does not find them.
func testAccCheckTeamMember(role string, present bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		team := s.RootModule().Resources["costnative_team.test"].Primary.ID
		user := s.RootModule().Resources["data.costnative_user.member"].Primary.Attributes["id"]
		members, err := testAccTeamMembers(team)
		if err != nil {
			return err
		}
		found := slices.ContainsFunc(members, func(m costnative.TeamMember) bool {
			return m.UserID == user && (!present || string(m.Role) == role)
		})
		if found != present {
			return fmt.Errorf("team %s members = %+v, want %s present=%v as %q", team, members, user, present, role)
		}
		return nil
	}
}
