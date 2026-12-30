package resources

import (
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
)

// The values of the contract's enums the resources take, for oneOf.

var costBases = []costnative.CostBasis{
	costnative.CostBasisBilled, costnative.CostBasisEffective, costnative.CostBasisList, costnative.CostBasisContracted,
}

var sharedCostDisplays = []costnative.SharedCostDisplay{
	costnative.SharedCostDisplaySplit, costnative.SharedCostDisplayShownOnItsOwn,
}

var granularities = validators.Granularities()

var comparisonModes = []costnative.ComparisonMode{
	costnative.ComparisonModePreviousPeriod, costnative.ComparisonModeSamePeriodLastYear,
	costnative.ComparisonModeNone,
}
