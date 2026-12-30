package resources

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// filterRecordKey is the private state key holding the filterRecord of the last read or write.
const filterRecordKey = "cost_filters"

// filterRecord is the JSON document the API stored for each CQL filter the state holds, by the SHA-256
// of the text. The API stores a filter as JSON and only the API translates CQL, so without the record
// every refresh would ask for every filter again. It is keyed by text and not by position, because the
// rules of a virtual tag, the series of a report and the inputs of a calculation can trade places.
type filterRecord map[string]string

// filterMemory is what a mapping knows of the configured CQL filters before it asks the API.
type filterMemory struct {
	record filterRecord
	// written says the object mapped answers a write, so what it stores for a text the record does not
	// hold is the translation of that text, which the write sent.
	written bool
}

func filterKey(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// keepConfiguredFilter returns the configured filter while it means the stored one, and the stored
// one otherwise. The API stores and returns every filter as one canonical JSON document, so without
// this a filter written as CQL, or as JSON in any other spelling the API accepts, would plan a change
// on every refresh and fail apply as an inconsistent result. JSON is compared as the filter the API
// reads it as, without a request. CQL is compared by what the API stored for it before, and only a
// text without a record, or whose stored filter changed, is translated by the API, which owns the
// grammar. With nothing configured, as after an import, the stored value is taken as jsonencode
// writes it. A CQL text it keeps goes into kept with the document it means.
func (m filterMemory) keepConfiguredFilter(
	ctx context.Context, client *costnative.Client, configured types.String, stored *string, kept filterRecord,
) (types.String, error) {
	if stored == nil {
		return types.StringNull(), nil
	}
	if configured.IsNull() || configured.IsUnknown() {
		return types.StringValue(asJSONEncodeWrites(*stored)), nil
	}

	text := configured.ValueString()
	if !isCQL(text) {
		if sameFilter(text, *stored) {
			return configured, nil
		}
		return types.StringValue(*stored), nil
	}

	key := filterKey(text)
	recorded, known := m.record[key]
	if known && sameFilter(recorded, *stored) || !known && m.written {
		kept[key] = *stored
		return configured, nil
	}
	translated, err := client.TranslateCostFilter(ctx, costnative.TranslateCostFilterRequest{Filter: &text})
	if err != nil {
		return types.StringNull(), err
	}
	if translated.Filter != nil && sameFilter(*translated.Filter, *stored) {
		kept[key] = *stored
		return configured, nil
	}
	return types.StringValue(*stored), nil
}

// setFilterRecord replaces the record by the one of the filters the state now holds.
func setFilterRecord(ctx context.Context, private privateState, record filterRecord) diag.Diagnostics {
	if absent(private) {
		return nil
	}
	if len(record) == 0 {
		return private.SetKey(ctx, filterRecordKey, nil)
	}
	value, err := json.Marshal(record)
	if err != nil {
		var diags diag.Diagnostics
		diags.AddError("Failed to keep the stored cost filters", err.Error())
		return diags
	}
	return private.SetKey(ctx, filterRecordKey, value)
}

// getFilterRecord is the record of the last read or write, empty while the state holds no CQL filter.
func getFilterRecord(ctx context.Context, private privateState, diags *diag.Diagnostics) filterRecord {
	if absent(private) {
		return nil
	}
	raw, d := private.GetKey(ctx, filterRecordKey)
	diags.Append(d...)
	if d.HasError() || len(raw) == 0 {
		return nil
	}
	var record filterRecord
	if err := json.Unmarshal(raw, &record); err != nil {
		diags.AddError("Failed to read the stored cost filters", err.Error())
	}
	return record
}
