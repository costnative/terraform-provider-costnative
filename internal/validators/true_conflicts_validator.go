package validators

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type trueConflictsValidator struct {
	others []string
}

// TrueConflictsWith refuses a true boolean beside any of the root attributes others names. False is
// allowed beside them, unlike with the framework's ConflictsWith, so a module can compute the
// boolean from the attribute it alternates with. An unknown value on either side leaves the check to
// the apply.
func TrueConflictsWith(others ...string) validator.Bool {
	return trueConflictsValidator{others: others}
}

func (v trueConflictsValidator) Description(_ context.Context) string {
	return "must not be true when one of these is set: " + strings.Join(v.others, ", ")
}

func (v trueConflictsValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v trueConflictsValidator) ValidateBool(ctx context.Context, req validator.BoolRequest, resp *validator.BoolResponse) {
	if !req.ConfigValue.ValueBool() {
		return
	}

	for _, other := range v.others {
		var value attr.Value
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(other), &value)...)
		if value == nil || value.IsNull() || value.IsUnknown() {
			continue
		}
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Attribute Combination",
			fmt.Sprintf("%s cannot be specified when %s is true.", other, req.Path))
	}
}
