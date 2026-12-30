// Package apidiag turns a failed API call into the diagnostic resources and data sources report.
package apidiag

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// AddError adds the error diagnostic for a failed API call. A 403 for a capability the API token
// lacks says which one: a token's capabilities are fixed when it is created, so the fix is a new
// token that carries it, not a retry. In a resource bound by Resource, or a data source by DataSource,
// a refused field is put on the argument that holds it.
func AddError(diags *diag.Diagnostics, summary string, err error) {
	if capability, ok := costnative.MissingCapability(err); ok {
		diags.AddError(summary, fmt.Sprintf(
			"The API token lacks `%s`; create a token that carries it in Settings, API tokens. (%s)", capability, err))
		return
	}
	var refused *costnative.CostnativeError
	if errors.As(err, &refused) && len(refused.FieldErrors) > 0 {
		diags.Append(refusal{ErrorDiagnostic: diag.NewErrorDiagnostic(summary, err.Error()), err: err, refused: refused})
		return
	}
	diags.AddError(summary, err.Error())
}

// refusal is the diagnostic of a call the API refused for some of its fields. It reads as any other until
// the binding of its resource, which knows the arguments, puts them in its place.
type refusal struct {
	diag.ErrorDiagnostic
	err     error
	refused *costnative.CostnativeError
}

// Equal compares what a reader sees, since an error may hold what does not compare.
func (r refusal) Equal(other diag.Diagnostic) bool {
	o, ok := other.(refusal)
	return ok && r.ErrorDiagnostic.Equal(o.ErrorDiagnostic)
}

// place replaces each refusal in diags with one diagnostic for each argument it names. The fields that name
// none stay together in the API's words.
func place(diags diag.Diagnostics, find func(field string) (argument, bool)) diag.Diagnostics {
	var placed diag.Diagnostics
	for _, d := range diags {
		r, ok := d.(refusal)
		if !ok {
			placed.Append(d)
			continue
		}
		var rest []costnative.FieldError
		for _, refused := range r.refused.FieldErrors {
			found, ok := find(refused.Field)
			if !ok {
				rest = append(rest, refused)
				continue
			}
			placed.AddAttributeError(found.path, r.Summary(), found.name+": "+refused.Reason+"\n\n"+r.without(refused.Reason))
		}
		if len(rest) == len(r.refused.FieldErrors) {
			placed.AddError(r.Summary(), r.Detail())
		} else if len(rest) > 0 {
			placed.AddError(r.Summary(), r.saying(r.refused.Detail, rest))
		}
	}
	return placed
}

// without is the error with neither its fields nor a detail that only repeats reason: the status, the code
// and the id to quote to support.
func (r refusal) without(reason string) string {
	detail := r.refused.Detail
	if strings.EqualFold(detail, reason) {
		detail = ""
	}
	return r.saying(detail, nil)
}

// saying is the whole error, what was wrapped around the API's included, with another detail and other fields.
func (r refusal) saying(detail string, fields []costnative.FieldError) string {
	changed := costnative.CostnativeError{
		Status: r.refused.Status, Code: r.refused.Code, Detail: detail, FieldErrors: fields,
		TraceID: r.refused.TraceID, RequestID: r.refused.RequestID, RetryAfter: r.refused.RetryAfter,
	}
	return strings.Replace(r.err.Error(), r.refused.Error(), changed.Error(), 1)
}

func hasRefusal(diags diag.Diagnostics) bool {
	return slices.ContainsFunc(diags, func(d diag.Diagnostic) bool {
		_, ok := d.(refusal)
		return ok
	})
}
