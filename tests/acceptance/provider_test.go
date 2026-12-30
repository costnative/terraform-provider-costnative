package acceptance

import (
	"fmt"
	"os"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"costnative": providerserver.NewProtocol6WithError(provider.New("test")()),
}

func testAccPreCheck(t *testing.T) {
	if v := os.Getenv("COSTNATIVE_TERRAFORM_TOKEN"); v == "" {
		t.Fatal("COSTNATIVE_TERRAFORM_TOKEN must be set for acceptance tests")
	}
}

// testAccWorkspaceFixture is a workspace of the test's own, so a workspace-scoped resource needs no
// COSTNATIVE_WORKSPACE_ID and leaves nothing behind in a shared one.
func testAccWorkspaceFixture(name string) string {
	return fmt.Sprintf(`
resource "costnative_workspace" "fixture" {
  deletion_protection = false
  name     = %q
  currency = "EUR"
}
`, name+"-ws")
}
