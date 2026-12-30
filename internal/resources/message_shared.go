package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// maxMessageNote is the longest note the API takes on a budget's or a cost alert's messages.
const maxMessageNote = 300

// messageNoteValidator refuses at plan a note the API refuses at apply by its length. It counts as the
// API does: the trimmed text, so a heredoc's trailing newline is free, in UTF-16 units, so an umlaut
// is one character and not the two bytes it is written in.
type messageNoteValidator struct{}

func (messageNoteValidator) Description(_ context.Context) string {
	return fmt.Sprintf("must be 1 to %d characters", maxMessageNote)
}

func (v messageNoteValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v messageNoteValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	length := utf16Length(strings.TrimSpace(req.ConfigValue.ValueString()))
	if length < 1 || length > maxMessageNote {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid note",
			fmt.Sprintf("%s %s, got %d.", req.Path, v.Description(ctx), length))
	}
}
