package validators

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type distinctIgnoringCaseValidator struct{}

// DistinctIgnoringCase requires a set of strings to name each value once, compared without case
// and without the spaces around it. A set holds "Prod" and " prod" as two values, which the API refuses
// at apply as one named twice; the comparison upper-cases each value, as the API's ordinal comparison ignoring case does. An unknown
// value leaves the check to the apply.
func DistinctIgnoringCase() validator.Set {
	return distinctIgnoringCaseValidator{}
}

func (v distinctIgnoringCaseValidator) Description(_ context.Context) string {
	return "must name each value once, compared without case and surrounding spaces"
}

func (v distinctIgnoringCaseValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v distinctIgnoringCaseValidator) ValidateSet(_ context.Context, req validator.SetRequest, resp *validator.SetResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	seen := map[string]string{}
	for _, element := range req.ConfigValue.Elements() {
		value, ok := element.(types.String)
		if !ok || value.IsNull() {
			continue
		}
		if value.IsUnknown() {
			return
		}
		key := strings.ToUpper(strings.TrimSpace(value.ValueString()))
		if first, repeated := seen[key]; repeated {
			resp.Diagnostics.AddAttributeError(req.Path, "Duplicate value",
				fmt.Sprintf("Name each value once: values compare without case and surrounding spaces, so %q and %q are one.", first, value.ValueString()))
			return
		}
		seen[key] = value.ValueString()
	}
}
