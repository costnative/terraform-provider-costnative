package validators

import "github.com/costnative/terraform-provider-costnative/internal/costnative"

// RelativeDateRanges are the windows that move with the day: every one but custom, which takes dates.
func RelativeDateRanges() []costnative.DateRange {
	return []costnative.DateRange{
		costnative.DateRangeThisMonth,
		costnative.DateRangeLastMonth,
		costnative.DateRangeLast7Days,
		costnative.DateRangeLast30Days,
		costnative.DateRangeLast90Days,
		costnative.DateRangeYearToDate,
		costnative.DateRangeThisQuarter,
		costnative.DateRangeLastQuarter,
		costnative.DateRangeThisYear,
		costnative.DateRangeLastYear,
		costnative.DateRangeLast3Days,
		costnative.DateRangeLast14Days,
		costnative.DateRangeLast3Months,
		costnative.DateRangeLast6Months,
		costnative.DateRangeLast12Months,
		costnative.DateRangeLast24Months,
		costnative.DateRangeLast36Months,
		costnative.DateRangeLast3CompleteMonths,
		costnative.DateRangeLast6CompleteMonths,
		costnative.DateRangeLast12CompleteMonths,
		costnative.DateRangeLast24CompleteMonths,
		costnative.DateRangeLast36CompleteMonths,
		costnative.DateRangeThroughMonthEnd,
		costnative.DateRangeThroughNextMonth,
		costnative.DateRangeThroughNext3Months,
		costnative.DateRangeThroughNext6Months,
		costnative.DateRangeThisWeek,
		costnative.DateRangeLastWeek,
		costnative.DateRangeLast4Weeks,
		costnative.DateRangeLast12Weeks,
		costnative.DateRangeLast4CompleteWeeks,
		costnative.DateRangeLast12CompleteWeeks,
		costnative.DateRangeThroughQuarterEnd,
		costnative.DateRangeThroughYearEnd,
	}
}
