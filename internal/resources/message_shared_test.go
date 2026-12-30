package resources

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestMessageNoteValidatorCountsAsTheAPIDoes(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		note    types.String
		refused bool
	}{
		"none":                               {types.StringNull(), false},
		"unknown":                            {types.StringUnknown(), false},
		"300 characters":                     {types.StringValue(strings.Repeat("a", 300)), false},
		"300 characters in a heredoc":        {types.StringValue(strings.Repeat("a", 300) + "\n"), false},
		"300 umlauts, which are 600 bytes":   {types.StringValue(strings.Repeat("ü", 300)), false},
		"150 emoji, two UTF-16 units each":   {types.StringValue(strings.Repeat("🚀", 150)), false},
		"301 characters":                     {types.StringValue(strings.Repeat("a", 301)), true},
		"151 emoji, which the API refuses":   {types.StringValue(strings.Repeat("🚀", 151)), true},
		"empty":                              {types.StringValue(""), true},
		"nothing but a heredoc's line break": {types.StringValue(" \n"), true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var resp validator.StringResponse
			messageNoteValidator{}.ValidateString(context.Background(),
				validator.StringRequest{Path: path.Root("message_note"), ConfigValue: tc.note}, &resp)
			if got := resp.Diagnostics.HasError(); got != tc.refused {
				t.Errorf("refused = %t, want %t: %v", got, tc.refused, resp.Diagnostics)
			}
		})
	}
}
