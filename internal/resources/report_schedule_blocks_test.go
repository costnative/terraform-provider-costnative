package resources

import (
	"context"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// State keeps a configured zone the API stored in its own spelling, and takes the API's id for
// any other zone, an alias's target included, and when nothing was configured.
func TestSameTimeZoneKeepsOnlyASpellingOfTheStoredZone(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		configured types.String
		returned   string
		want       types.String
	}{
		{"exact", types.StringValue("Europe/Berlin"), "Europe/Berlin", types.StringValue("Europe/Berlin")},
		{"padded", types.StringValue(" Europe/Berlin "), "Europe/Berlin", types.StringValue(" Europe/Berlin ")},
		{"case variant", types.StringValue("europe/berlin"), "Europe/Berlin", types.StringValue("europe/berlin")},
		{"alias stored as itself", types.StringValue("US/Eastern"), "US/Eastern", types.StringValue("US/Eastern")},
		{"alias against its target", types.StringValue("US/Eastern"), "America/New_York", types.StringValue("America/New_York")},
		{"another zone", types.StringValue("Europe/Berlin"), "Europe/Paris", types.StringValue("Europe/Paris")},
		{"unset", types.StringNull(), "UTC", types.StringValue("UTC")},
		{"unknown", types.StringUnknown(), "UTC", types.StringValue("UTC")},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := sameTimeZone(c.configured, c.returned); !got.Equal(c.want) {
				t.Errorf("sameTimeZone(%s, %q) = %s, want %s", c.configured, c.returned, got, c.want)
			}
		})
	}
}

// A block read back keeps what the configuration left out where the API answers its default, and
// the configured spelling of a decimal or a text the API stores differently but means the same.
func TestScheduleBlocksListKeepsTheConfigurationWhereTheAPIMeansTheSame(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	five, eight, ten := 5, 8, 10
	half, other, noPercent := costnative.Decimal("12.50000000"), costnative.Decimal("3.00000000"), 0.0

	configured, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: scheduleBlockAttrTypes}, []ReportScheduleBlockModel{
		blockModel("topGroups", func(m *ReportScheduleBlockModel) {}),
		blockModel("topGroups", func(m *ReportScheduleBlockModel) { m.Limit = types.Int64Value(8) }),
		blockModel("changes", func(m *ReportScheduleBlockModel) { m.MinAmount = types.StringValue("12.5") }),
		blockModel("text", func(m *ReportScheduleBlockModel) { m.Text = types.StringValue("one\r\ntwo") }),
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	answered := []costnative.ReportScheduleBlock{
		{Type: "topGroups", Limit: &five},
		{Type: "topGroups", Limit: &eight},
		{Type: "changes", Limit: &ten, MinAmount: &half, MinPercent: &noPercent, Direction: costnative.Ptr(costnative.ChangeDirection("both")), Layout: costnative.Ptr(costnative.ChangeLayout("tree")),
			GroupBy: []costnative.ReportGrouping{{Dimension: "serviceName"}}},
		{Type: "text", Text: costnative.Ptr("one\ntwo")},
		{Type: "changes", Limit: &five, MinAmount: &other, MinPercent: &noPercent, Direction: costnative.Ptr(costnative.ChangeDirection("decreases")), Layout: costnative.Ptr(costnative.ChangeLayout("table")),
			GroupBy: []costnative.ReportGrouping{{Dimension: "serviceName"}}},
	}

	list := scheduleBlocksList(ctx, configured, answered, &diags)
	if diags.HasError() {
		t.Fatal(diags)
	}
	var got []ReportScheduleBlockModel
	if diags := list.ElementsAs(ctx, &got, false); diags.HasError() {
		t.Fatal(diags)
	}
	checks := []struct {
		name string
		ok   bool
	}{
		{"an unconfigured default limit reads back", got[0].Limit.Equal(types.Int64Value(5))},
		{"a configured limit reads back", got[1].Limit.Equal(types.Int64Value(8))},
		{"a configured decimal keeps its spelling", got[2].MinAmount.Equal(types.StringValue("12.5"))},
		{"an unconfigured zero reads back", got[2].MinPercent.Equal(types.Float64Value(0))},
		{"unconfigured defaults read back", got[2].Limit.Equal(types.Int64Value(10)) &&
			got[2].Direction.Equal(types.StringValue("both")) && got[2].Layout.Equal(types.StringValue("tree"))},
		{"an option the block does not take stays out", got[0].Direction.IsNull() && got[0].MinAmount.IsNull()},
		{"a text with other line breaks keeps its spelling", got[3].Text.Equal(types.StringValue("one\r\ntwo"))},
		{"a block the configuration lacks reads back whole", got[4].Limit.Equal(types.Int64Value(5)) &&
			got[4].MinAmount.Equal(types.StringValue("3")) && got[4].MinPercent.Equal(types.Float64Value(0)) &&
			got[4].Direction.Equal(types.StringValue("decreases")) && got[4].Layout.Equal(types.StringValue("table"))},
	}
	for _, c := range checks {
		if !c.ok {
			t.Errorf("%s: %+v", c.name, got)
		}
	}

	if none := scheduleBlocksList(ctx, configured, nil, &diags); !none.IsNull() {
		t.Errorf("no blocks answered = %s, want null", none)
	}
}

// The API stores every line break it reads as \n, \r\n as one, so a text spelled with any of them is
// the stored one, and a text with other words or another number of lines is not.
func TestSameTextReadsEveryLineBreakTheAPIDoes(t *testing.T) {
	t.Parallel()
	for _, brk := range []string{"\n", "\r\n", "\r", "\f", "\u0085", "\u2028", "\u2029"} {
		if !sameText(types.StringValue("one"+brk+"two"), "one\ntwo") {
			t.Errorf("%q is not read as a line break", brk)
		}
		if sameText(types.StringValue("one"+brk+"two"), "one\n\ntwo") {
			t.Errorf("%q is read as two line breaks", brk)
		}
	}
	for _, other := range []types.String{types.StringValue("one\vtwo"), types.StringValue("one two"), types.StringNull(), types.StringUnknown()} {
		if sameText(other, "one\ntwo") {
			t.Errorf("%s is read as the stored text", other)
		}
	}
}

// Read without prior blocks, as after an import, takes every option the API answers at its default
// as left out and writes an amount in its shortest form, the way a configuration spells them.
func TestScheduleBlocksListWithoutPriorBlocksReadsAsTheyAreConfigured(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	five, eight, ten := 5, 8, 10
	zero, half := costnative.Decimal("0.00000000"), costnative.Decimal("25.50000000")
	noPercent, threePercent := 0.0, 3.0
	answered := []costnative.ReportScheduleBlock{
		{Type: "summary"},
		{Type: "changes", Limit: &ten, MinAmount: &half, MinPercent: &noPercent, Direction: costnative.Ptr(costnative.ChangeDirection("both")), Layout: costnative.Ptr(costnative.ChangeLayout("tree")),
			GroupBy: []costnative.ReportGrouping{{Dimension: "serviceName"}}},
		{Type: "topGroups", Limit: &five},
		{Type: "topGroups", Limit: &eight},
		{Type: "changes", Limit: &five, MinAmount: &zero, MinPercent: &threePercent, Direction: costnative.Ptr(costnative.ChangeDirection("decreases")), Layout: costnative.Ptr(costnative.ChangeLayout("table")),
			GroupBy: []costnative.ReportGrouping{{Dimension: "serviceName"}}},
		{Type: "text", Text: costnative.Ptr("Spend for {report}")},
	}

	var diags diag.Diagnostics
	for _, prior := range []types.List{
		types.ListNull(types.ObjectType{AttrTypes: scheduleBlockAttrTypes}),
		types.ListUnknown(types.ObjectType{AttrTypes: scheduleBlockAttrTypes}),
	} {
		list := scheduleBlocksList(ctx, prior, answered, &diags)
		if diags.HasError() {
			t.Fatal(diags)
		}
		var got []ReportScheduleBlockModel
		if diags := list.ElementsAs(ctx, &got, false); diags.HasError() {
			t.Fatal(diags)
		}
		checks := []struct {
			name string
			ok   bool
		}{
			{"a changes block's defaults read back", got[1].Limit.Equal(types.Int64Value(10)) && got[1].MinPercent.Equal(types.Float64Value(0)) &&
				got[1].Direction.Equal(types.StringValue("both")) && got[1].Layout.Equal(types.StringValue("tree"))},
			{"a decimal reads in its shortest form", got[1].MinAmount.Equal(types.StringValue("25.5"))},
			{"a topGroups block's default limit reads back", got[2].Limit.Equal(types.Int64Value(5))},
			{"another limit reads back", got[3].Limit.Equal(types.Int64Value(8))},
			{"options off their defaults read back", got[4].Limit.Equal(types.Int64Value(5)) && got[4].MinAmount.Equal(types.StringValue("0")) &&
				got[4].MinPercent.Equal(types.Float64Value(3)) && got[4].Direction.Equal(types.StringValue("decreases")) &&
				got[4].Layout.Equal(types.StringValue("table"))},
			{"a text reads back", got[5].Text.Equal(types.StringValue("Spend for {report}"))},
		}
		for _, c := range checks {
			if !c.ok {
				t.Errorf("prior %s: %s: %+v", prior, c.name, got)
			}
		}
	}
}

func blockModel(kind string, set func(*ReportScheduleBlockModel)) ReportScheduleBlockModel {
	m := ReportScheduleBlockModel{
		BreakdownBlockModel: BreakdownBlockModel{
			Type:       types.StringValue(kind),
			Limit:      types.Int64Null(),
			GroupBy:    types.ListNull(costReportGroupingType),
			MinAmount:  types.StringNull(),
			MinPercent: types.Float64Null(),
			Direction:  types.StringNull(),
			Layout:     types.StringNull(),
		},
		Text: types.StringNull(),
	}
	set(&m)
	return m
}
