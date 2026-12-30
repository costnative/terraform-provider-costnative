package validators

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestPositiveDecimalAcceptsWhatTheAPIAccepts(t *testing.T) {
	for value, ok := range map[string]bool{
		"500": true, "1250.50": true, "0.00000001": true,
		"0": false, "0.00": false, "-1": false, "1e3": false, "1.123456789": false, "": false,
	} {
		resp := &validator.StringResponse{}
		PositiveDecimal().ValidateString(context.Background(), validator.StringRequest{
			Path: path.Root("amount"), ConfigValue: types.StringValue(value),
		}, resp)
		if resp.Diagnostics.HasError() == ok {
			t.Errorf("%q: valid = %v, want %v", value, !resp.Diagnostics.HasError(), ok)
		}
	}

	for _, value := range []types.String{types.StringUnknown(), types.StringNull()} {
		resp := &validator.StringResponse{}
		PositiveDecimal().ValidateString(context.Background(), validator.StringRequest{ConfigValue: value}, resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("%v: an unknown or absent amount is left to the apply", value)
		}
	}
}

func TestPositiveDecimalDescribesTheAcceptedForm(t *testing.T) {
	if got := PositiveDecimal().MarkdownDescription(context.Background()); got != PositiveDecimal().Description(context.Background()) || got == "" {
		t.Errorf("markdown description %q", got)
	}
}
