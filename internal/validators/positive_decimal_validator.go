package validators

import (
	"context"
	"math/big"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type positiveDecimalValidator struct{}

// PositiveDecimal is Decimal for an amount the API refuses at zero, where leaving the attribute out is
// how a configuration says there is none.
func PositiveDecimal() validator.String {
	return positiveDecimalValidator{}
}

func (positiveDecimalValidator) Description(_ context.Context) string {
	return "must be a decimal amount above 0 with at most 8 decimals, such as \"1250.50\""
}

func (v positiveDecimalValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v positiveDecimalValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	parsed, err := costnative.ParseDecimal(req.ConfigValue.ValueString())
	if err == nil {
		var amount *big.Rat
		amount, err = parsed.Rat()
		if err == nil && amount.Sign() > 0 {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Invalid amount", v.Description(ctx))
}
