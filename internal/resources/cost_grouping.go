package resources

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

const (
	// AWS's 128-character tag key behind userAttribute/, the longest prefix it writes on a cost row.
	costReportMaxGroupingKeyLength = 142
	virtualTagIDPrefix             = "vtag_"
	publicIDPayloadLength          = 22
	lookupIDPrefix                 = "alk_"
	// The API's limit on a lookup table's column name.
	lookupMaxColumnNameLength = 64
)

// CostReportGroupingModel is one dimension cost is grouped by, as every group_by lists them.
type CostReportGroupingModel struct {
	Dimension types.String `tfsdk:"dimension"`
	Key       types.String `tfsdk:"key"`
}

var costReportGroupingAttrTypes = map[string]attr.Type{
	"dimension": types.StringType,
	"key":       types.StringType,
}

var costReportGroupingType = types.ObjectType{AttrTypes: costReportGroupingAttrTypes}

// groupingAttributes is the {dimension, key} every group_by, and what a report counts, is made of.
func groupingAttributes() map[string]schema.Attribute {
	dimensions := make([]string, 0)
	for _, dimension := range validators.CostGroupDimensions() {
		dimensions = append(dimensions, "`"+string(dimension)+"`")
	}
	return map[string]schema.Attribute{
		"dimension": schema.StringAttribute{
			Required: true,
			Description: "One of " + strings.Join(dimensions, ", ") + ". `cluster` and `namespace` group Kubernetes cost by the " +
				"cluster and namespace it was allocated to.",
			Validators: []validator.String{oneOf(validators.CostGroupDimensions()...)},
		},
		"key": schema.StringAttribute{
			Optional: true,
			Description: fmt.Sprintf("What the dimension needs to name a group. Only `tag`, `virtualTag` and `lookupColumn` take "+
				"one: the tag key, at most %d characters, for `tag`, the `id` of a `costnative_virtual_tag`, not its `key`, for "+
				"`virtualTag`, and the `id` of a `costnative_lookup_table` and one of its column names, joined by a dot, for "+
				"`lookupColumn`.", costReportMaxGroupingKeyLength),
			Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
		},
	}
}

// validateCostReportGrouping holds each entry of the group_by at root to the API's rules: tag,
// virtualTag and lookupColumn name a key, a virtualTag one shaped as a virtual tag ID and a
// lookupColumn one as a lookup table's ID and column, no other dimension one, and no dimension and
// key twice, which also keeps segment to one entry. A value still unknown is left to the API.
func validateCostReportGrouping(ctx context.Context, list types.List, root path.Path, diags *diag.Diagnostics) {
	var slots []types.Object
	diags.Append(list.ElementsAs(ctx, &slots, true)...)
	seen := map[string]int{}
	for i, object := range slots {
		if object.IsUnknown() {
			continue
		}
		var slot CostReportGroupingModel
		diags.Append(object.As(ctx, &slot, basetypes.ObjectAsOptions{})...)
		if slot.Dimension.IsUnknown() || slot.Key.IsUnknown() {
			continue
		}
		at := root.AtListIndex(i)
		dimension, key := slot.Dimension.ValueString(), slot.Key.ValueString()
		if problem := groupingKeyProblem(dimension, key); problem != "" {
			diags.AddAttributeError(at, "Invalid grouping", fmt.Sprintf("%s: %s.", at, problem))
		}
		identity := dimension + "\x00" + key
		if first, repeated := seen[identity]; repeated {
			diags.AddAttributeError(at, "Invalid grouping",
				fmt.Sprintf("%s repeats %s: cost is grouped by each dimension and key once.", at, root.AtListIndex(first)))
			continue
		}
		seen[identity] = i
	}
}

// groupingKeyProblem says what the API refuses about a dimension's key, or is empty.
func groupingKeyProblem(dimension, key string) string {
	const (
		tag          = string(costnative.CostGroupDimensionTag)
		virtualTag   = string(costnative.CostGroupDimensionVirtualTag)
		lookupColumn = string(costnative.CostGroupDimensionLookupColumn)
	)
	keyed := dimension == tag || dimension == virtualTag || dimension == lookupColumn
	switch {
	case !keyed && key != "":
		return fmt.Sprintf("only %s, %s and %s take a key; %s does not", tag, virtualTag, lookupColumn, dimension)
	case !keyed:
		return ""
	case strings.TrimSpace(key) == "":
		return fmt.Sprintf("grouping by %s needs the key it groups on", dimension)
	case utf16Length(key) > costReportMaxGroupingKeyLength:
		return fmt.Sprintf("a grouping key is at most %d characters", costReportMaxGroupingKeyLength)
	case dimension == virtualTag && !isPublicID(key, virtualTagIDPrefix):
		return fmt.Sprintf("grouping by %s names the virtual tag's id (%s...), not its key %q", virtualTag, virtualTagIDPrefix, key)
	case dimension == lookupColumn && !isLookupColumn(key):
		return fmt.Sprintf("grouping by %s names a lookup table's id and one of its columns, joined by a dot "+
			"(%s....team), not %q", lookupColumn, lookupIDPrefix, key)
	}
	return ""
}

// isLookupColumn is whether key is a lookup table's ID, a dot and a column name the API takes: the
// ID ends at the first dot, since it holds none and a column name may.
func isLookupColumn(key string) bool {
	id, column, found := strings.Cut(key, ".")
	return found && isPublicID(id, lookupIDPrefix) && strings.TrimSpace(column) != "" &&
		utf16Length(column) <= lookupMaxColumnNameLength
}

// isPublicID is whether id has the case-sensitive prefix and a base64url payload of a public ID's
// length. The API also requires the payload's last character to be the canonical spelling of its
// GUID, which this leaves to the API.
func isPublicID(id, prefix string) bool {
	payload, prefixed := strings.CutPrefix(id, prefix)
	if !prefixed || len(payload) != publicIDPayloadLength {
		return false
	}
	for _, c := range payload {
		switch {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9', c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}

// utf16Length is a string's length as the API counts it, in UTF-16 code units.
func utf16Length(s string) int {
	return len(utf16.Encode([]rune(s)))
}

// plannedGrouping is a group_by as a request sends it: nil, which leaves it out, while it is unset or
// unknown, and an empty list for an empty one.
func plannedGrouping(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.ReportGroupingRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var slots []CostReportGroupingModel
	diags.Append(list.ElementsAs(ctx, &slots, false)...)
	groupings := make([]costnative.ReportGroupingRequest, len(slots))
	for i, slot := range slots {
		groupings[i] = costnative.ReportGroupingRequest{
			Dimension: costnative.CostGroupDimension(slot.Dimension.ValueString()), Key: knownString(slot.Key),
		}
	}
	return &groupings
}

// groupingList is the API's grouping as a group_by list, empty where the API answers none.
func groupingList(slots []costnative.ReportGrouping) types.List {
	elements := make([]attr.Value, len(slots))
	for i, slot := range slots {
		elements[i] = groupingObject(string(slot.Dimension), slot.Key)
	}
	return types.ListValueMust(costReportGroupingType, elements)
}

func groupingObject(dimension string, key *string) types.Object {
	return types.ObjectValueMust(costReportGroupingAttrTypes, map[string]attr.Value{
		"dimension": types.StringValue(dimension),
		"key":       optionalString(key),
	})
}
