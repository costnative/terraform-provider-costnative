package acceptance

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccClient talks to the API the provider under test talks to, so a check can look behind
// Terraform at what exists.
func testAccClient() *costnative.Client {
	var opts []costnative.Option
	if baseURL := os.Getenv("COSTNATIVE_BASE_URL"); baseURL != "" {
		opts = append(opts, costnative.WithBaseURL(baseURL))
	}
	c, err := costnative.New(os.Getenv("COSTNATIVE_TERRAFORM_TOKEN"), opts...)
	if err != nil {
		panic(fmt.Sprintf("the acceptance environment makes no client: %v", err))
	}
	return c
}

// existsFunc reports whether the API still has the object id.
type existsFunc func(ctx context.Context, c *costnative.Client, id string) (bool, error)

// existsByGet is the existsFunc of the objects get reads, such as (*costnative.Client).GetFolder.
func existsByGet[T any](get func(c *costnative.Client, ctx context.Context, id string, opts ...costnative.RequestOption) (*T, error)) existsFunc {
	return func(ctx context.Context, c *costnative.Client, id string) (bool, error) {
		_, err := get(c, ctx, id)
		if costnative.IsNotFound(err) {
			return false, nil
		}
		return err == nil, err
	}
}

// testAccCheckGone is a CheckDestroy: it fails while the API still has any resourceType object the
// last state held.
func testAccCheckGone(resourceType string, exists existsFunc) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		c := testAccClient()
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}
			if err := testAccCheckObjectGone(c, exists, rs.Primary.ID); err != nil {
				return fmt.Errorf("%s: %w", resourceType, err)
			}
		}
		return nil
	}
}

func testAccCheckObjectGone(c *costnative.Client, exists existsFunc, id string) error {
	found, err := exists(context.Background(), c, id)
	if err != nil {
		return fmt.Errorf("looking up %s: %w", id, err)
	}
	if found {
		return fmt.Errorf("%s still exists after destroy", id)
	}
	return nil
}

// trackedObject is one object's ID, remembered from an earlier step's state.
type trackedObject struct {
	id string
}

// testAccRemember records the object address holds, for testAccCheckRemoved in a later step.
func testAccRemember(address string, into *trackedObject) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not in state", address)
		}
		*into = trackedObject{id: rs.Primary.ID}
		return nil
	}
}

// testAccCheckRemoved checks that removing a resource from the configuration deleted its object
// while the workspace fixture still exists. Deleting the workspace could take its objects with it,
// which would hide a delete that did nothing from testAccCheckGone.
func testAccCheckRemoved(object *trackedObject, exists existsFunc) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if object.id == "" {
			return fmt.Errorf("no object was remembered")
		}
		return testAccCheckObjectGone(testAccClient(), exists, object.id)
	}
}

// testAccImportPlansNothing imports address with an import block by its ID and requires a plan with no changes against the configuration it was created from.
func testAccImportPlansNothing(address string) resource.TestStep {
	return resource.TestStep{
		ResourceName:    address,
		ImportState:     true,
		ImportStateKind: resource.ImportBlockWithID,
		ImportPlanChecks: resource.ImportPlanChecks{
			PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
		},
	}
}

// testAccKeepsID records the ID address holds the first time it runs and fails any later step
// whose ID differs, so an update in place is told from a replacement.
func testAccKeepsID(address string, id *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not in state", address)
		}
		if *id == "" {
			*id = rs.Primary.ID
			return nil
		}
		if rs.Primary.ID != *id {
			return fmt.Errorf("%s ID = %s, want the same %s: it was replaced, not updated", address, rs.Primary.ID, *id)
		}
		return nil
	}
}

// testAccRequireEnv returns the value of the environment variable name, which holds what an
// acceptance test needs beyond COSTNATIVE_TERRAFORM_TOKEN. Without TF_ACC the test skips first, as every
// acceptance test does, since CI's unit run sets CI but no TF_ACC. In an acceptance run without the
// value the test fails under CI, so a runner that stops passing it cannot turn the tests that need
// it into silent skips with the suite green, and skips elsewhere. TestAcceptanceSkipsFailUnderCI
// refuses the t.Skip, t.Skipf and t.SkipNow calls written in the package's function declarations
// outside this helper, the unset-TF_ACC branches and the tests it allows, and sees no other way a
// test can skip.
func testAccRequireEnv(t testing.TB, name, what string) string {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests run with TF_ACC set")
	}
	value := os.Getenv(name)
	if value == "" {
		if os.Getenv("CI") != "" {
			t.Fatalf("%s must hold %s under CI", name, what)
		}
		t.Skipf("%s is unset, and the test needs %s", name, what)
	}
	return value
}

// testAccUseSampleKey runs the test with COSTNATIVE_ACC_SAMPLE_API_KEY, a "Read only" token of the
// seeded sample organization, whose cost history holds the anomalies, commitments and
// savings findings the acceptance organization has none of.
func testAccUseSampleKey(t *testing.T) {
	t.Helper()
	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", testAccRequireEnv(t, "COSTNATIVE_ACC_SAMPLE_API_KEY", `the seeded sample organization's "Read only" token`))
}

// testAccCheckEveryElem checks that the list attribute list of address holds at least atLeast
// elements, and that in every one each attribute named in checks passes its check.
func testAccCheckEveryElem(address, list string, atLeast int, checks map[string]func(string) error) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not in state", address)
		}
		count, err := strconv.Atoi(rs.Primary.Attributes[list+".#"])
		if err != nil {
			return fmt.Errorf("%s: %s.# is not a count: %w", address, list, err)
		}
		if count < atLeast {
			return fmt.Errorf("%s: %s holds %d elements, want at least %d", address, list, count, atLeast)
		}
		for i := range count {
			for attr, check := range checks {
				key := fmt.Sprintf("%s.%d.%s", list, i, attr)
				if err := check(rs.Primary.Attributes[key]); err != nil {
					return fmt.Errorf("%s: %s: %w", address, key, err)
				}
			}
		}
		return nil
	}
}

// testAccEquals is a testAccCheckEveryElem check that the attribute is want.
func testAccEquals(want string) func(string) error {
	return func(got string) error {
		if got != want {
			return fmt.Errorf("got %q, want %q", got, want)
		}
		return nil
	}
}

// testAccNotEmpty is a testAccCheckEveryElem check that the attribute holds a value.
func testAccNotEmpty(got string) error {
	if got == "" {
		return fmt.Errorf("empty, want a value")
	}
	return nil
}

// testAccSampleWorkspace reads the seeded sample organization's one workspace, as
// data.costnative_workspace.sample.
const testAccSampleWorkspace = `
data "costnative_workspace" "sample" {
  name = "Default"
}
`
