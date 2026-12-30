package resources

import (
	"context"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The known* functions are an attribute as a request sends it: nil, which leaves the field out, while
// it is unset or not known. Around one, orNull empties the field instead when the attribute is unset.

// orNull is a field of an update that removing the attribute empties. An attribute the configuration
// can leave to the API must be known, because one that is not would empty the field too.
func orNull[T any](value *T) costnative.Nullable[T] {
	if value == nil {
		return costnative.Null[T]()
	}
	return costnative.Value(*value)
}

// whereSet is a field of an update that is left out while value is nil, never sent as null: a dashboard whose
// owner_user_id is removed keeps its owner, and a schedule takes null only for a day it does not have.
func whereSet[T any](value *T) costnative.Nullable[T] {
	if value == nil {
		return costnative.Nullable[T]{}
	}
	return costnative.Value(*value)
}

// orEmpty is a list of an update that the API clears with an empty one, as a list nothing narrows by never holds null.
func orEmpty[T any](values *[]T) *[]T {
	if values == nil {
		return &[]T{}
	}
	return values
}

// changed is value for an update that sends only what changed: nil while the plan has what the state has.
func changed[T any](plan, state attr.Value, value *T) *T {
	if plan.Equal(state) {
		return nil
	}
	return value
}

func knownString(value types.String) *string { return knownAs[string](value) }

// knownAs is knownString for a field with a type of its own, such as an enum:
// knownAs[costnative.TeamRole](plan.Role).
func knownAs[T ~string](value types.String) *T {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return costnative.Ptr(T(value.ValueString()))
}

func knownDecimal(value types.String) *costnative.Decimal { return knownAs[costnative.Decimal](value) }

func knownInt(value types.Int64) *int {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return costnative.Ptr(int(value.ValueInt64()))
}

func knownFloat(value types.Float64) *float64 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return value.ValueFloat64Pointer()
}

func knownBool(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return value.ValueBoolPointer()
}

// oneOf refuses at plan a value the API does not name, in the API's own spelling.
func oneOf[T ~string](values ...T) validator.String {
	texts := make([]string, len(values))
	for i, value := range values {
		texts[i] = string(value)
	}
	return stringvalidator.OneOf(texts...)
}

// textCollection is a types.List or a types.Set.
type textCollection interface {
	attr.Value
	ElementsAs(ctx context.Context, target any, allowUnhandled bool) diag.Diagnostics
}

// knownStrings is a list or a set of texts, such as IDs.
func knownStrings(ctx context.Context, value textCollection, diags *diag.Diagnostics) *[]string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	texts := []string{}
	diags.Append(value.ElementsAs(ctx, &texts, false)...)
	return &texts
}

// knownStringsAs is knownStrings for a field whose texts have a type of their own, such as an enum.
func knownStringsAs[T ~string](ctx context.Context, value textCollection, diags *diag.Diagnostics) *[]T {
	texts := knownStrings(ctx, value, diags)
	if texts == nil {
		return nil
	}
	typed := make([]T, len(*texts))
	for i, text := range *texts {
		typed[i] = T(text)
	}
	return &typed
}

// optionalString is a field the API may answer null, enums included.
func optionalString[T ~string](value *T) types.String {
	if value == nil {
		return types.StringNull()
	}
	return types.StringValue(string(*value))
}

func optionalInt(value *int) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*value))
}

func timeText(value time.Time) types.String { return types.StringValue(value.Format(time.RFC3339)) }

// setOfStrings is a list the API answers as a set attribute. None is an unset attribute, so the
// attribute's validator refuses an empty set.
func setOfStrings(values []string) types.Set {
	if len(values) == 0 {
		return types.SetNull(types.StringType)
	}
	return types.SetValueMust(types.StringType, textValues(values))
}

func textValues(values []string) []attr.Value {
	texts := make([]attr.Value, len(values))
	for i, value := range values {
		texts[i] = types.StringValue(value)
	}
	return texts
}
