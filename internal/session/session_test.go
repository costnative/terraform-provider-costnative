package session

import (
	"slices"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
)

func TestMissing(t *testing.T) {
	const (
		viewWorkspace = costnative.APITokenCapabilityViewWorkspace
		manageTagKeys = costnative.APITokenCapabilityManageTagKeys
		unknown       = costnative.APITokenCapability("fly_to_the_moon")
	)
	for name, tc := range map[string]struct {
		carries, needs, want []costnative.APITokenCapability
	}{
		"a token carrying every need": {
			carries: []costnative.APITokenCapability{manageTagKeys, viewWorkspace},
			needs:   []costnative.APITokenCapability{viewWorkspace, manageTagKeys},
		},
		"nothing needed": {carries: nil, needs: nil},
		"only what is absent": {
			carries: []costnative.APITokenCapability{viewWorkspace},
			needs:   []costnative.APITokenCapability{viewWorkspace, manageTagKeys},
			want:    []costnative.APITokenCapability{manageTagKeys},
		},
		"in the order asked, not the token's or the alphabet's": {
			needs: []costnative.APITokenCapability{viewWorkspace, unknown, manageTagKeys},
			want:  []costnative.APITokenCapability{viewWorkspace, unknown, manageTagKeys},
		},
		"a need asked twice is named once": {
			needs: []costnative.APITokenCapability{manageTagKeys, viewWorkspace, manageTagKeys},
			want:  []costnative.APITokenCapability{manageTagKeys, viewWorkspace},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := Missing(&costnative.Me{Capabilities: tc.carries}, tc.needs...)
			if !slices.Equal(got, tc.want) {
				t.Errorf("Missing = %q, want %q", got, tc.want)
			}
			if len(tc.want) == 0 && got != nil {
				t.Errorf("Missing = %#v, want nil when the token carries every need", got)
			}
		})
	}
}
