package acceptance

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A shared segment that configures no split divides its pool by direct cost, imports without one, is
// renamed in place, and is deleted while its workspace stays.
func TestAccSharedSegment_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const address = "costnative_shared_segment.shared"
	var created trackedObject
	config := func(name string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_shared_segment" "shared" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}
`, name)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_shared_segment", segmentExists),
		Steps: []resource.TestStep{
			{
				Config: config("Cluster"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "name", "Cluster"),
					resource.TestCheckNoResourceAttr(address, "split.method"),
					testAccSharedSegmentStored(address, "Cluster", "proportional", 0),
					testAccRemember(address, &created),
				),
			},
			testAccImportPlansNothing(address),
			{
				Config: config("Platform"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: testAccSharedSegmentStored(address, "Platform", "proportional", 0),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, segmentExists),
			},
			testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_shared_segment", "  name = \"Default\"\n"),
		},
	})
}

// testAccSharedSegmentStored reads the shared segment back through the API, so its name and split are
// what it stored, not what the provider kept in state.
func testAccSharedSegmentStored(address, name, method string, targets int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		stored, err := testAccClient().GetSegment(context.Background(), s.RootModule().Resources[address].Primary.ID)
		if err != nil {
			return err
		}
		if !stored.IsShared || testAccOrNone(stored.Name) != name || stored.Split == nil ||
			string(stored.Split.Method) != method || len(stored.Split.Targets) != targets {
			return fmt.Errorf("%s stored shared %t, name %q and split %+v, want a shared segment %q split %s over %d targets",
				address, stored.IsShared, testAccOrNone(stored.Name), stored.Split, name, method, targets)
		}
		return nil
	}
}

// A shared segment splits its pool by percent across two direct segments, changes to an
// even split in place, and imports with both, planning nothing.
func TestAccSharedSegment_split(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var sharedID string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_shared_segment", segmentExists),
		Steps: []resource.TestStep{
			{
				Config: testAccSharedSegmentConfig(rName, `
  split = {
    method = "percent"
    targets = [
      { segment_id = costnative_segment.checkout.id, percent = 60 },
      { segment_id = costnative_segment.payments.id, percent = 40 },
    ]
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "name", "Cluster"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.method", "percent"),
					resource.TestCheckResourceAttrPair("costnative_shared_segment.shared", "split.targets.0.segment_id", "costnative_segment.checkout", "id"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.targets.0.percent", "60"),
					resource.TestCheckResourceAttrPair("costnative_shared_segment.shared", "split.targets.1.segment_id", "costnative_segment.payments", "id"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.targets.1.percent", "40"),
					testAccKeepsID("costnative_shared_segment.shared", &sharedID),
				),
			},
			{
				Config: testAccSharedSegmentConfig(rName, `
  split = {
    method  = "even"
    targets = [{ segment_id = costnative_segment.checkout.id }, { segment_id = costnative_segment.payments.id }]
  }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_shared_segment.shared", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.method", "even"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.targets.#", "2"),
					resource.TestCheckNoResourceAttr("costnative_shared_segment.shared", "split.targets.0.percent"),
					testAccKeepsID("costnative_shared_segment.shared", &sharedID),
				),
			},
			testAccImportPlansNothing("costnative_shared_segment.shared"),
		},
	})
}

// A shared segment splits its pool by a business metric's team labels, each direct segment taking
// its listed labels or a pattern, changes to an even split in place, which drops the metric, and
// imports with both, planning nothing. The label column and a match value are sent padded, which the
// API trims, so the apply holds the configured ones.
func TestAccSharedSegment_metricSplit(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var sharedID string
	metric := fmt.Sprintf(`
resource "costnative_business_metric" "requests" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = "request"
  label_columns = ["team", "cluster", "app"]
}
`, rName+" requests")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_shared_segment", segmentExists),
		Steps: []resource.TestStep{
			{
				Config: testAccSharedSegmentConfig(rName, `
  split = {
    method             = "businessMetric"
    business_metric_id = costnative_business_metric.requests.id
    label_column       = " team"
    targets = [
      { segment_id = costnative_segment.checkout.id, match_values = [" checkout", "web"] },
      { segment_id = costnative_segment.payments.id, match_pattern = "^pay" },
    ]
  }`) + metric,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.method", "businessMetric"),
					resource.TestCheckResourceAttrPair("costnative_shared_segment.shared", "split.business_metric_id", "costnative_business_metric.requests", "id"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.label_column", " team"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.targets.0.match_values.#", "2"),
					resource.TestCheckTypeSetElemAttr("costnative_shared_segment.shared", "split.targets.0.match_values.*", " checkout"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.targets.1.match_pattern", "^pay"),
					testAccKeepsID("costnative_shared_segment.shared", &sharedID),
				),
			},
			{
				// Joined on the cluster and a tag, each label read through a pattern; the API trims
				// the tag key and the configured spelling stays in state.
				Config: testAccSharedSegmentConfig(rName, `
  split = {
    method             = "businessMetric"
    business_metric_id = costnative_business_metric.requests.id
    label_column       = "team"
    label_pattern      = "^([a-z]+)-"
    join_keys = [
      { field = "cluster", label_column = "cluster" },
      { field = "tag", tag_key = " app", label_column = "app" },
    ]
    targets = [{ segment_id = costnative_segment.checkout.id }]
  }`) + metric,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.label_pattern", "^([a-z]+)-"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.join_keys.#", "2"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.join_keys.0.field", "cluster"),
					resource.TestCheckNoResourceAttr("costnative_shared_segment.shared", "split.join_keys.0.tag_key"),
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.join_keys.1.tag_key", " app"),
					testAccKeepsID("costnative_shared_segment.shared", &sharedID),
				),
			},
			{
				Config: testAccSharedSegmentConfig(rName, `
  split = {
    method  = "even"
    targets = [{ segment_id = costnative_segment.checkout.id }, { segment_id = costnative_segment.payments.id }]
  }`) + metric,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_shared_segment.shared", "split.method", "even"),
					resource.TestCheckNoResourceAttr("costnative_shared_segment.shared", "split.business_metric_id"),
					resource.TestCheckNoResourceAttr("costnative_shared_segment.shared", "split.join_keys.#"),
					resource.TestCheckNoResourceAttr("costnative_shared_segment.shared", "split.targets.0.match_values.#"),
					testAccKeepsID("costnative_shared_segment.shared", &sharedID),
				),
			},
			testAccImportPlansNothing("costnative_shared_segment.shared"),
		},
	})
}

// testAccSharedSegmentConfig is two direct segments and a shared segment named Cluster whose split
// is split. The split names the direct segments, so Terraform destroys the shared segment
// first, as the API requires.
func testAccSharedSegmentConfig(name, split string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_segment" "checkout" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Checkout team"
  product      = "Checkout"
  cost_center  = "CC-1001"
}

resource "costnative_segment" "payments" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Payments team"
  product      = "Payments"
  cost_center  = "CC-1002"
}

resource "costnative_shared_segment" "shared" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Cluster"
%s
}
`, split)
}

// The name and the number of targets sit at the limits the provider holds, which are the API's, so an
// API that lowers one refuses an apply the provider's plan let through.
func TestAccSharedSegment_atTheLimits(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	name := testAccDistinctValues("name", 1, 200)[0]
	const address = "costnative_shared_segment.shared"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_shared_segment", segmentExists),
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_segment" "target" {
  count        = 100
  workspace_id = costnative_workspace.fixture.id
  name         = "Target ${count.index}"
  product      = "Shared pool"
  cost_center  = "CC-2000"
}

resource "costnative_shared_segment" "shared" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  split = {
    method  = "even"
    targets = [for s in costnative_segment.target : { segment_id = s.id }]
  }
}
`, name),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(address, "name", name),
				resource.TestCheckResourceAttr(address, "split.targets.#", "100"),
				testAccSharedSegmentStored(address, name, "even", 100),
			),
		}},
	})
}
