package acceptance

import (
	"context"
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Every write the provider makes carries the ETag of its last read or write as If-Match, so a
// version the API answers that a later read would not match fails an apply with 412. A folder,
// renamed outside Terraform, is read again by the next plan, renamed back in place, and deleted:
// each with the version that read left. A stale version is refused and changes nothing.
func TestAccEntityTags_folderChangedOutsideTerraform(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var folderID, staleTag string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_folder", existsByGet((*costnative.Client).GetFolder)),
		Steps: []resource.TestStep{
			{
				Config: testAccEntityTagFolderConfig(rName, "Original"),
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources["costnative_folder.f"]
					folderID = rs.Primary.ID
					folder, err := testAccClient().GetFolder(context.Background(), folderID)
					if err != nil {
						return err
					}
					staleTag = folder.ETag
					return nil
				},
			},
			{
				PreConfig: func() {
					name := "Renamed outside Terraform"
					c := testAccClient()
					if _, err := c.UpdateFolder(context.Background(), folderID,
						costnative.UpdateFolderRequest{Name: &name}, costnative.IfMatch(staleTag)); err != nil {
						t.Fatalf("renaming outside Terraform: %v", err)
					}
					if _, err := c.UpdateFolder(context.Background(), folderID,
						costnative.UpdateFolderRequest{Name: &name}, costnative.IfMatch(staleTag)); !costnative.IsPreconditionFailed(err) {
						t.Fatalf("a second write with the same, now stale, ETag answered %v, want 412", err)
					}
				},
				Config: testAccEntityTagFolderConfig(rName, "Original"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_folder.f", "name", "Original"),
					func(*terraform.State) error {
						folder, err := testAccClient().GetFolder(context.Background(), folderID)
						if err != nil {
							return err
						}
						if folder.Name != "Original" {
							return fmt.Errorf("name = %q, want the apply to have renamed it back", folder.Name)
						}
						return nil
					},
				),
			},
		},
	})
}

func testAccEntityTagFolderConfig(name, folder string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_folder" "f" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}
`, folder)
}

// A segment changed outside Terraform is read again by the next plan, whose version the apply writes
// the configuration back with.
func TestAccEntityTags_segmentChangedOutsideTerraform(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var segmentID string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_segment", segmentExists),
		Steps: []resource.TestStep{
			{
				Config: testAccSegmentConfig(rName, "Checkout", "CC-1001"),
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources["costnative_segment.test"]
					segmentID = rs.Primary.ID
					return nil
				},
			},
			{
				PreConfig: func() {
					product := "Changed outside Terraform"
					if _, err := testAccClient().UpdateSegment(context.Background(), segmentID,
						costnative.UpdateSegmentRequest{Product: costnative.Value(product)}); err != nil {
						t.Fatalf("changing the segment outside Terraform: %v", err)
					}
				},
				Config: testAccSegmentConfig(rName, "Checkout", "CC-1001"),
				Check: func(*terraform.State) error {
					segment, err := testAccClient().GetSegment(context.Background(), segmentID)
					if err != nil {
						return err
					}
					if got := testAccOrNone(segment.Product); got != "Checkout" {
						return fmt.Errorf("product = %q, want the apply to have written it back", got)
					}
					return nil
				},
			},
		},
	})
}
