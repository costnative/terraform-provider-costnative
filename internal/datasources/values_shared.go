package datasources

import (
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The optional* functions are a field the API may answer null, null then too.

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

func optionalInt64(value *int64) types.Int64 { return types.Int64PointerValue(value) }

func optionalTime(value *time.Time) types.String {
	if value == nil {
		return types.StringNull()
	}
	return timeText(*value)
}

func timeText(value time.Time) types.String { return types.StringValue(value.Format(time.RFC3339)) }

// oneOf refuses at plan a text that is none of the API's values, in their exact spelling.
func oneOf[T ~string](values ...T) validator.String {
	texts := make([]string, len(values))
	for i, value := range values {
		texts[i] = string(value)
	}
	return stringvalidator.OneOf(texts...)
}
