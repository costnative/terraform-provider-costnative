package validators

import (
	"context"
	"encoding/base64"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type httpsAddressValidator struct{}

// HTTPSAddress requires an https address with a host. Its errors leave the value out, because the path of a webhook's
// address often carries a token.
func HTTPSAddress() validator.String {
	return httpsAddressValidator{}
}

func (httpsAddressValidator) Description(context.Context) string {
	return "must be an https:// address"
}

func (v httpsAddressValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v httpsAddressValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	address, err := url.Parse(strings.TrimSpace(req.ConfigValue.ValueString()))
	if err != nil || !strings.EqualFold(address.Scheme, "https") || address.Hostname() == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid address", "The address "+v.Description(ctx)+".")
	}
}

const (
	signingSecretPrefix   = "whsec_"
	signingSecretMinBytes = 24
	signingSecretMaxBytes = 64
)

type signingSecretValidator struct{}

// SigningSecret requires a webhook's secret in the form the API takes. Its error leaves the value out.
func SigningSecret() validator.String {
	return signingSecretValidator{}
}

func (signingSecretValidator) Description(context.Context) string {
	return "must be whsec_ followed by the padded base64 of 24 to 64 random bytes"
}

func (v signingSecretValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v signingSecretValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	encoded, prefixed := strings.CutPrefix(req.ConfigValue.ValueString(), signingSecretPrefix)
	key, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if !prefixed || err != nil || len(key) < signingSecretMinBytes || len(key) > signingSecretMaxBytes {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid signing secret",
			"The secret "+v.Description(ctx)+", such as `printf 'whsec_%s' \"$(openssl rand -base64 32)\"` writes.")
	}
}
