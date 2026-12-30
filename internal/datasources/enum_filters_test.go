package datasources

import (
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// A filter the provider checks at plan accepts every value the contract declares for it, and
// nothing else.
func TestEnumFiltersMatchTheContract(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		dataSource datasource.DataSource
		attribute  string
		schema     string
	}{
		{NewAnomaliesDataSource(), "severities", "AnomalySeverity"},
		{NewCommitmentsDataSource(), "statuses", "CommitmentExpiryStatus"},
		{NewCommitmentsDataSource(), "types", "CommitmentType"},
		{NewCommitmentsDataSource(), "payment_options", "CommitmentPaymentOption"},
		{NewSavingsFindingsDataSource(), "stages", "SavingsFindingStage"},
		{NewAnomaliesDataSource(), "statuses", "AnomalyStatus"},
		{NewSavingsFindingsDataSource(), "sources", "SavingsFindingSource"},
		{NewSavingsFindingsDataSource(), "types", "SavingsFindingType"},
		{NewSavingsFindingsDataSource(), "efforts", "SavingsFindingRating"},
	} {
		accepted := acceptedValues(t, attributeOf(tc.dataSource, tc.attribute), tc.attribute)
		declared := contractEnum(t, tc.schema)
		slices.Sort(accepted)
		slices.Sort(declared)
		if !slices.Equal(accepted, declared) {
			t.Errorf("%s accepts %v, the contract's %s declares %v", tc.attribute, accepted, tc.schema, declared)
		}
	}
}
