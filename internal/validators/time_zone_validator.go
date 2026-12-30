package validators

import (
	"context"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // The machine Terraform runs on may have no time zones of its own, as Windows has none.
	"unicode"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type timeZoneValidator struct{}

// TimeZone requires an IANA time zone as the API takes one: trimmed, in any case that differs from the name's own by
// whole words, and never the machine's own zone.
func TimeZone() validator.String {
	return timeZoneValidator{}
}

func (timeZoneValidator) Description(context.Context) string {
	return "must be an IANA time zone, such as \"Europe/Berlin\""
}

func (v timeZoneValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v timeZoneValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if !isTimeZone(strings.TrimSpace(req.ConfigValue.ValueString())) {
		resp.Diagnostics.AddAttributeError(req.Path, "Unknown time zone",
			fmt.Sprintf("%q %s.", req.ConfigValue.ValueString(), v.Description(ctx)))
	}
}

func isTimeZone(name string) bool {
	// Go reads the empty name as UTC and Local as the machine's zone. The API knows neither.
	if name == "" || strings.EqualFold(name, "local") {
		return false
	}
	for _, spelled := range []string{name, titled(name), strings.ToUpper(name)} {
		if _, err := time.LoadLocation(spelled); err == nil {
			return true
		}
	}
	return false
}

// titled spells a zone as its names are: every word with a capital, but for the small ones inside a place's name, as
// in America/Port_of_Spain and America/Port-au-Prince, and for the two words with a second capital.
func titled(name string) string {
	const breaks = "/_-"
	var out strings.Builder
	for rest := strings.ToLower(name); rest != ""; {
		word := rest
		if end := strings.IndexAny(rest, breaks); end >= 0 {
			word = rest[:end+1]
		}
		rest = rest[len(word):]
		switch strings.TrimRight(word, breaks) {
		case "of", "es", "au":
			out.WriteString(word)
		case "mcmurdo":
			out.WriteString("McMurdo")
		case "dumontdurville":
			out.WriteString("DumontDUrville")
		default:
			first, size := utf8.DecodeRuneInString(word)
			out.WriteString(string(unicode.ToUpper(first)) + word[size:])
		}
	}
	return out.String()
}
