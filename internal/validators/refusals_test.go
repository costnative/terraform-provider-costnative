package validators

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestTextValidatorsTakeWhatTheAPITakes(t *testing.T) {
	secret := func(bytes int) string {
		return "whsec_" + base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", bytes)))
	}
	for name, tc := range map[string]struct {
		check  validator.String
		values map[string]bool
	}{
		"Date": {Date(), map[string]bool{
			"2026-09-30": true, "2028-02-29": true,
			"2026-02-29": false, "2026-9-30": false, "2026-09-30T00:00:00Z": false, "": false,
		}},
		"TimeZone": {TimeZone(), map[string]bool{
			"Europe/Berlin": true, " Europe/Berlin ": true, "europe/berlin": true, "UTC": true, "utc": true, "Etc/GMT+5": true,
			"america/port_of_spain": true, "antarctica/mcmurdo": true, "ANTARCTICA/DUMONTDURVILLE": true, "AMERICA/PORT-AU-PRINCE": true, "America/Argentina/Buenos_Aires": true,
			"": false, " ": false, "Local": false, "local": false, "Europe/Frankfurt": false, "+02:00": false, "../UTC": false,
		}},
		"HTTPSAddress": {HTTPSAddress(), map[string]bool{
			"https://hooks.example.com/a": true, "HTTPS://hooks.example.com": true, " https://hooks.example.com/a ": true,
			"http://hooks.example.com/a": false, "https:///a": false, "https://:443/a": false, "hooks.example.com": false, "": false,
		}},
		"SigningSecret": {SigningSecret(), map[string]bool{
			secret(24): true, secret(32): true, secret(64): true,
			secret(23): false, secret(65): false, strings.TrimPrefix(secret(32), "whsec_"): false,
			strings.TrimRight(secret(32), "="): false, "whsec_not base64": false, "": false,
		}},
		"BudgetLineAmount": {BudgetLineAmount(), map[string]bool{
			"0": true, "0.00": true, "12.5": true, "12.50000000": true, "9999999999999999.99": true,
			"-1": false, "0.001": false, "10000000000000000": false, "ten": false, "": false,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			for value, ok := range tc.values {
				resp := &validator.StringResponse{}
				tc.check.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("a"), ConfigValue: types.StringValue(value)}, resp)
				if resp.Diagnostics.HasError() == ok {
					t.Errorf("%q: valid = %v, want %v", value, !ok, ok)
				}
			}
			for _, value := range []types.String{types.StringUnknown(), types.StringNull()} {
				resp := &validator.StringResponse{}
				tc.check.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("a"), ConfigValue: value}, resp)
				if resp.Diagnostics.HasError() {
					t.Errorf("%v is refused", value)
				}
			}
			if tc.check.MarkdownDescription(context.Background()) == "" {
				t.Error("no description")
			}
		})
	}
}

func TestARefusedWebhookIsNeverRepeated(t *testing.T) {
	for _, check := range []validator.String{HTTPSAddress(), SigningSecret()} {
		resp := &validator.StringResponse{}
		check.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("a"), ConfigValue: types.StringValue("http://x.example/do-not-echo")}, resp)
		for _, d := range resp.Diagnostics {
			if strings.Contains(d.Summary()+d.Detail(), "do-not-echo") {
				t.Errorf("the error repeats the value: %s", d.Detail())
			}
		}
	}
}

func TestTwoDecimals(t *testing.T) {
	for value, ok := range map[float64]bool{-10: true, 12.25: true, 0.1: true, 33.33: true, 12.125: false, 0.001: false, 1e-9: false} {
		resp := &validator.Float64Response{}
		TwoDecimals().ValidateFloat64(context.Background(), validator.Float64Request{Path: path.Root("a"), ConfigValue: types.Float64Value(value)}, resp)
		if resp.Diagnostics.HasError() == ok {
			t.Errorf("%v: valid = %v, want %v", value, !ok, ok)
		}
	}
	resp := &validator.Float64Response{}
	TwoDecimals().ValidateFloat64(context.Background(), validator.Float64Request{ConfigValue: types.Float64Unknown()}, resp)
	if resp.Diagnostics.HasError() || TwoDecimals().MarkdownDescription(context.Background()) == "" {
		t.Error("an unknown number is refused, or the check has no description")
	}
}
