package resources

import (
	"fmt"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dateRanges are the windows a cost report, a dashboard and a dashboard's widget can be saved with.
var dateRanges = append(validators.RelativeDateRanges(), costnative.DateRangeCustom)

// comparisonModeAttribute is the earlier period every report widget of a dashboard, or one widget, compares with.
func comparisonModeAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true,
		Description: description + " `previousPeriod` is the period of the same length before, and `samePeriodLastYear` the same " +
			"days a year earlier.",
		Validators: []validator.String{oneOf(costnative.ComparisonModePreviousPeriod, costnative.ComparisonModeSamePeriodLastYear)},
	}
}

// changedOrNull is a field of an update that sends only what changed: absent while the plan has what
// the state has, and null, which empties it, where the plan has none.
func changedOrNull[T any](plan, state attr.Value, value *T) costnative.Nullable[T] {
	if plan.Equal(state) {
		return costnative.Nullable[T]{}
	}
	return orNull(value)
}

// validateCustomWindow refuses at plan the days the API refuses at apply: a custom window without both of
// them, and either beside a window that has a name or is left out. at holds the attributes.
func validateCustomWindow(interval, start, end types.String, at path.Path, diags *diag.Diagnostics) {
	validateDays("date_range", interval, start, end, at, diags)
}

// validateDays is validateCustomWindow for any choice that takes days only as custom, which the attribute
// named chooser holds.
func validateDays(chooser string, chosen, start, end types.String, at path.Path, diags *diag.Diagnostics) {
	if chosen.IsUnknown() {
		return
	}
	// The two choices spell it the same.
	const custom = string(costnative.DateRangeCustom)
	isCustom := chosen.ValueString() == custom
	for _, day := range []struct {
		name  string
		value types.String
	}{{"start_date", start}, {"end_date", end}} {
		switch {
		case isCustom && day.value.IsNull():
			diags.AddAttributeError(at.AtName(day.name), "Missing day", fmt.Sprintf("%s = %q needs both start_date and end_date.", chooser, custom))
		case !isCustom && !day.value.IsNull():
			diags.AddAttributeError(at.AtName(day.name), "Day without a custom window",
				fmt.Sprintf("%s belongs to %s = %q. Remove it or set that.", day.name, chooser, custom))
		}
	}
}
