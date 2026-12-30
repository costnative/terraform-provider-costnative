package validators

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type dateValidator struct{}

// Date requires a day of the calendar as the API writes one.
func Date() validator.String {
	return dateValidator{}
}

func (dateValidator) Description(context.Context) string {
	return "must be a date as YYYY-MM-DD"
}

func (v dateValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v dateValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := time.Parse(time.DateOnly, req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid date",
			fmt.Sprintf("%q %s, such as \"2026-09-30\".", req.ConfigValue.ValueString(), v.Description(ctx)))
	}
}

type notBeforeValidator struct {
	first string
}

// NotBefore requires a last day that does not come before the first one, which the argument beside it holds. Where
// either is no date, its own validator has said so.
func NotBefore(first string) validator.String {
	return notBeforeValidator{first: first}
}

func (v notBeforeValidator) Description(context.Context) string {
	return "must not be before " + v.first
}

func (v notBeforeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v notBeforeValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	last, err := time.Parse(time.DateOnly, req.ConfigValue.ValueString())
	if err != nil {
		return
	}
	var beside attr.Value
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, req.Path.ParentPath().AtName(v.first), &beside)...)
	text, ok := beside.(types.String)
	if !ok {
		return
	}
	first, err := time.Parse(time.DateOnly, text.ValueString())
	if err == nil && last.Before(first) {
		resp.Diagnostics.AddAttributeError(req.Path, "Days in the wrong order",
			fmt.Sprintf("%s %s, which is %s.", req.ConfigValue.ValueString(), v.Description(ctx), text.ValueString()))
	}
}
