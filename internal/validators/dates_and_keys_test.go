package validators

import (
	"context"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
)

func TestEnumListsHoldTheirValuesOnce(t *testing.T) {
	keys, intervals := ProviderKeys(), RelativeDateRanges()
	if !slices.Contains(keys, costnative.ProviderKeyAWS) {
		t.Error("ProviderKeys leaves out AWS")
	}
	if !slices.Contains(intervals, costnative.DateRangeLastMonth) {
		t.Error("RelativeDateRanges leaves out last month")
	}
	if slices.Contains(intervals, costnative.DateRangeCustom) {
		t.Error("RelativeDateRanges holds custom, which takes dates of its own")
	}
	slices.Sort(keys)
	if len(slices.Compact(slices.Clone(keys))) != len(keys) {
		t.Error("ProviderKeys names a provider twice")
	}
	slices.Sort(intervals)
	if len(slices.Compact(slices.Clone(intervals))) != len(intervals) {
		t.Error("RelativeDateRanges names a window twice")
	}
}

func TestNotBefore(t *testing.T) {
	for name, tc := range map[string]struct {
		first, last string
		refused     bool
	}{
		"after":            {"2026-01-01", "2026-01-02", false},
		"same day":         {"2026-01-01", "2026-01-01", false},
		"before":           {"2026-01-02", "2026-01-01", true},
		"last is no date":  {"2026-01-02", "x", false},
		"first is no date": {"x", "2026-01-01", false},
	} {
		t.Run(name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			NotBefore("start").ValidateString(context.Background(), validator.StringRequest{
				Path:        path.Root("end"),
				ConfigValue: types.StringValue(tc.last),
				Config: tfsdk.Config{
					Schema: schema.Schema{Attributes: map[string]schema.Attribute{"start": schema.StringAttribute{Optional: true}}},
					Raw: tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{"start": tftypes.String}},
						map[string]tftypes.Value{"start": tftypes.NewValue(tftypes.String, tc.first)}),
				},
			}, resp)
			if resp.Diagnostics.HasError() != tc.refused {
				t.Errorf("diagnostics = %v, want refused = %v", resp.Diagnostics, tc.refused)
			}
		})
	}
}
