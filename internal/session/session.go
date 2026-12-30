// Package session is what the provider hands its resources once it is configured: the API client
// and the token that client authenticates with, read from GET /v1/me, so a resource can tell at
// plan time whether the token can do what it is about to do.
package session

import (
	"slices"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
)

// Session is a configured provider's client and its token.
type Session struct {
	Client *costnative.Client
	Me     *costnative.Me
	// Timeout is the provider's timeout argument, zero where it is left out.
	Timeout time.Duration
	// WorkspaceUnknown is set while the provider's workspace_id is configured and known only after apply.
	WorkspaceUnknown bool
	// Filters is what the API said about the cost filters this provider block plans.
	Filters FilterAnswers
}

// Missing returns the capabilities of needs the token does not carry, each once and in the order
// asked, or nil when it carries them all.
func Missing(me *costnative.Me, needs ...costnative.APITokenCapability) []costnative.APITokenCapability {
	var missing []costnative.APITokenCapability
	for _, need := range needs {
		if !slices.Contains(me.Capabilities, need) && !slices.Contains(missing, need) {
			missing = append(missing, need)
		}
	}
	return missing
}
