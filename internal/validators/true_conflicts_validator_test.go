package validators

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestTrueConflictsWith(t *testing.T) {
	for name, tc := range map[string]struct {
		value   types.Bool
		segment any
		owner   any
		refused []string
	}{
		"true alone":                {value: types.BoolValue(true)},
		"true beside a segment":     {value: types.BoolValue(true), segment: "seg_1", refused: []string{"owner_segment_id"}},
		"true beside a name":        {value: types.BoolValue(true), owner: "Dana", refused: []string{"owner_name"}},
		"true beside both":          {value: types.BoolValue(true), segment: "seg_1", owner: "Dana", refused: []string{"owner_segment_id", "owner_name"}},
		"true beside an unknown":    {value: types.BoolValue(true), segment: tftypes.UnknownValue},
		"true, unknown then a name": {value: types.BoolValue(true), segment: tftypes.UnknownValue, owner: "Dana", refused: []string{"owner_name"}},
		"false beside a segment":    {value: types.BoolValue(false), segment: "seg_1"},
		"omitted beside a segment":  {value: types.BoolNull(), segment: "seg_1"},
		"unknown beside a segment":  {value: types.BoolUnknown(), segment: "seg_1"},
	} {
		t.Run(name, func(t *testing.T) {
			attributes := map[string]tftypes.Type{"owner_segment_id": tftypes.String, "owner_name": tftypes.String}
			resp := &validator.BoolResponse{}
			TrueConflictsWith("owner_segment_id", "owner_name").ValidateBool(context.Background(), validator.BoolRequest{
				Path:        path.Root("without_owner"),
				ConfigValue: tc.value,
				Config: tfsdk.Config{
					Schema: schema.Schema{Attributes: map[string]schema.Attribute{
						"owner_segment_id": schema.StringAttribute{Optional: true},
						"owner_name":       schema.StringAttribute{Optional: true},
					}},
					Raw: tftypes.NewValue(tftypes.Object{AttributeTypes: attributes}, map[string]tftypes.Value{
						"owner_segment_id": tftypes.NewValue(tftypes.String, tc.segment),
						"owner_name":       tftypes.NewValue(tftypes.String, tc.owner),
					}),
				},
			}, resp)

			if len(resp.Diagnostics) != len(tc.refused) {
				t.Fatalf("diagnostics = %v, want one for each of %v", resp.Diagnostics, tc.refused)
			}
			for i, attribute := range tc.refused {
				if detail := resp.Diagnostics[i].Detail(); !strings.HasPrefix(detail, attribute+" cannot be specified") {
					t.Errorf("detail %q does not name %s", detail, attribute)
				}
			}
		})
	}
}
