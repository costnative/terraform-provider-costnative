package validators

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func stringSet(values ...attr.Value) types.Set {
	return types.SetValueMust(types.StringType, values)
}

func TestDistinctIgnoringCase(t *testing.T) {
	for name, tc := range map[string]struct {
		value  types.Set
		detail string
	}{
		"distinct":             {value: stringSet(types.StringValue("123456789012"), types.StringValue("sub-prod"))},
		"empty":                {value: stringSet()},
		"null":                 {value: types.SetNull(types.StringType)},
		"unknown until apply":  {value: types.SetUnknown(types.StringType)},
		"an unknown value":     {value: stringSet(types.StringValue("prod"), types.StringUnknown())},
		"a null value":         {value: stringSet(types.StringNull(), types.StringValue("prod"))},
		"case only":            {value: stringSet(types.StringValue("EU-Central-1"), types.StringValue("eu-central-1")), detail: `are one`},
		"spaces only":          {value: stringSet(types.StringValue("prod"), types.StringValue(" prod ")), detail: `are one`},
		"case and spaces":      {value: stringSet(types.StringValue(" checkout"), types.StringValue("Checkout")), detail: `are one`},
		"non-ASCII letters":    {value: stringSet(types.StringValue("Größe"), types.StringValue("GRÖSSE"))},
		"non-ASCII, case only": {value: stringSet(types.StringValue("größe"), types.StringValue("GRÖßE")), detail: `are one`},
	} {
		t.Run(name, func(t *testing.T) {
			resp := &validator.SetResponse{}
			DistinctIgnoringCase().ValidateSet(context.Background(), validator.SetRequest{
				Path:        path.Root("accounts"),
				ConfigValue: tc.value,
			}, resp)

			if tc.detail == "" {
				if resp.Diagnostics.HasError() {
					t.Fatalf("unexpected error: %v", resp.Diagnostics)
				}
				return
			}
			if !resp.Diagnostics.HasError() {
				t.Fatal("expected an error")
			}
			if detail := resp.Diagnostics[0].Detail(); !strings.Contains(detail, tc.detail) {
				t.Errorf("detail %q does not contain %q", detail, tc.detail)
			}
		})
	}
}
