package acceptance

import (
	"context"
	"os"
	"slices"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
)

// The suite's two tokens are pinned to what they claim to be: the main one is the "Read and write"
// preset, which leaves people, teams, notification channels and the audit log out, and the administration one names
// only capabilities the provider knows.
func TestAccTokens_areTheServedSet(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests run with TF_ACC set")
	}
	testAccPreCheck(t)
	ctx := context.Background()

	readWrite, err := testAccClient().GetMe(ctx)
	if err != nil {
		t.Fatalf("GET /v1/me with COSTNATIVE_TERRAFORM_TOKEN: %v", err)
	}
	administration := []costnative.APITokenCapability{
		costnative.APITokenCapabilityInviteUser, costnative.APITokenCapabilityCreateTeam, costnative.APITokenCapabilityManageTeam,
		costnative.APITokenCapabilityDeleteTeam, costnative.APITokenCapabilityManageWorkspaceAccess, costnative.APITokenCapabilityCreateNotificationChannel,
		costnative.APITokenCapabilityUpdateNotificationChannel, costnative.APITokenCapabilityDeleteNotificationChannel, costnative.APITokenCapabilityViewAuditLog,
	}
	for _, c := range administration {
		if slices.Contains(readWrite.Capabilities, c) {
			t.Errorf("the Read and write token carries %s, which the preset leaves out", c)
		}
	}
	for _, c := range []costnative.APITokenCapability{costnative.APITokenCapabilityAddWorkspaceConnection, costnative.APITokenCapabilityRemoveWorkspaceConnection} {
		if !slices.Contains(readWrite.Capabilities, c) {
			t.Errorf("the Read and write token lacks %s", c)
		}
	}

	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", testAccRequireEnv(t, "COSTNATIVE_ACC_ADMIN_API_KEY", "the administration token"))
	admin, err := testAccClient().GetMe(ctx)
	if err != nil {
		t.Fatalf("GET /v1/me with COSTNATIVE_ACC_ADMIN_API_KEY: %v", err)
	}
	known := fakeapi.Capabilities()
	for _, c := range admin.Capabilities {
		if !slices.Contains(known, c) {
			t.Errorf("the administration token carries %s, which the contract does not name", c)
		}
	}
	if admin.TokenType != costnative.APITokenTypeOrganization {
		t.Errorf("the administration token is a %s token, want organization", admin.TokenType)
	}
}
