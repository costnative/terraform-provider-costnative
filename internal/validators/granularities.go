package validators

import "github.com/costnative/terraform-provider-costnative/internal/costnative"

// Granularities are the bins the API splits cost over time by.
func Granularities() []costnative.Granularity {
	return []costnative.Granularity{
		costnative.GranularityHour, costnative.GranularityDay, costnative.GranularityWeek, costnative.GranularityMonth,
		costnative.GranularityQuarter, costnative.GranularityCumulative,
	}
}
