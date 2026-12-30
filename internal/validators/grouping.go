package validators

import "github.com/costnative/terraform-provider-costnative/internal/costnative"

// MaxCostGroupings is the most slots the API groups a cost report or a cost data read by.
const MaxCostGroupings = 4

// CostGroupDimensions is every dimension cost can be grouped by, in the API's spelling.
func CostGroupDimensions() []costnative.CostGroupDimension {
	return []costnative.CostGroupDimension{
		costnative.CostGroupDimensionProvider, costnative.CostGroupDimensionProviderName,
		costnative.CostGroupDimensionSubAccount, costnative.CostGroupDimensionServiceName,
		costnative.CostGroupDimensionRegion, costnative.CostGroupDimensionResourceName,
		costnative.CostGroupDimensionChargeCategory, costnative.CostGroupDimensionTag,
		costnative.CostGroupDimensionVirtualTag, costnative.CostGroupDimensionSegment,
		costnative.CostGroupDimensionCluster, costnative.CostGroupDimensionNamespace,
		costnative.CostGroupDimensionBillingAccount, costnative.CostGroupDimensionServiceCategory,
		costnative.CostGroupDimensionServiceSubcategory, costnative.CostGroupDimensionUsageUnit,
		costnative.CostGroupDimensionChargeClass, costnative.CostGroupDimensionTagged,
		costnative.CostGroupDimensionResourceID, costnative.CostGroupDimensionCommitmentStatus,
		costnative.CostGroupDimensionCommitmentType, costnative.CostGroupDimensionPricingCategory,
		costnative.CostGroupDimensionSKU, costnative.CostGroupDimensionCommitmentID,
		costnative.CostGroupDimensionOperation, costnative.CostGroupDimensionChargeDescription,
		costnative.CostGroupDimensionResourceType, costnative.CostGroupDimensionProductFamily,
		costnative.CostGroupDimensionSKUID, costnative.CostGroupDimensionInvoiceID,
		costnative.CostGroupDimensionInvoiceIssuer, costnative.CostGroupDimensionBillingPeriod,
		costnative.CostGroupDimensionResourceGroup, costnative.CostGroupDimensionAvailabilityZone,
		costnative.CostGroupDimensionChargeFrequency, costnative.CostGroupDimensionMarketplace,
		costnative.CostGroupDimensionRegionCountry, costnative.CostGroupDimensionWorkload,
		costnative.CostGroupDimensionNodePool, costnative.CostGroupDimensionMachineType,
		costnative.CostGroupDimensionMachineFamily, costnative.CostGroupDimensionLookupColumn,
		costnative.CostGroupDimensionPurchaseOption, costnative.CostGroupDimensionConnection,
	}
}
