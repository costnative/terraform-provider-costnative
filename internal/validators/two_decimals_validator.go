package validators

import (
	"context"
	"math/big"
	"strconv"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// twoDecimals is whether an amount has at most two decimals, trailing zeros apart.
func twoDecimals(amount *big.Rat) bool {
	return new(big.Rat).Mul(amount, big.NewRat(100, 1)).IsInt()
}

type lineAmountValidator struct{}

// BudgetLineAmount requires an amount a budget's line takes: as BudgetAmount, and 0 too.
func BudgetLineAmount() validator.String {
	return lineAmountValidator{}
}

func (lineAmountValidator) Description(context.Context) string {
	return "must be 0 or more, below 10,000,000,000,000,000, with at most 2 decimals"
}

func (v lineAmountValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v lineAmountValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	amount, err := costnative.Decimal(req.ConfigValue.ValueString()).Rat()
	if err != nil || amount.Sign() < 0 || amount.Cmp(budgetAmountLimit) >= 0 || !twoDecimals(amount) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid amount", v.Description(ctx))
	}
}

type twoDecimalsValidator struct{}

// TwoDecimals requires a number with at most two decimals, read as it is written.
func TwoDecimals() validator.Float64 {
	return twoDecimalsValidator{}
}

func (twoDecimalsValidator) Description(context.Context) string {
	return "must have at most 2 decimals"
}

func (v twoDecimalsValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v twoDecimalsValidator) ValidateFloat64(ctx context.Context, req validator.Float64Request, resp *validator.Float64Response) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	written := strconv.FormatFloat(req.ConfigValue.ValueFloat64(), 'f', -1, 64)
	if amount, ok := new(big.Rat).SetString(written); !ok || !twoDecimals(amount) {
		resp.Diagnostics.AddAttributeError(req.Path, "Too many decimals", written+" "+v.Description(ctx)+".")
	}
}
