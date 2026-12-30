package resources

import (
	"context"
	"errors"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/session"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// checkFilters fails a plan at each configured CQL filter at paths that the API cannot read, so a
// misspelled one stops the plan and not the apply half way through. Only the API knows the grammar, so
// it is asked for each text the private state holds no record of: a recorded one was read before.
//
// Only the API's own 400 is about the filter. After any other answer the plan stands, because the write
// checks the filter again. A value not known yet, and a text answers asks no more about, are left to the
// write too.
func checkFilters(
	ctx context.Context, client *costnative.Client, answers *session.FilterAnswers, paths []path.Expression,
	req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse,
) {
	if client == nil || len(paths) == 0 || req.Plan.Raw.IsNull() {
		return
	}
	record := getFilterRecord(ctx, req.Private, &resp.Diagnostics)
	for _, filter := range configuredFilters(ctx, paths, req, &resp.Diagnostics) {
		if _, known := record[filterKey(filter.text)]; known || !isCQL(filter.text) {
			continue
		}
		refusal := askAbout(ctx, client, answers, filter.text).Refusal
		if refusal != nil {
			resp.Diagnostics.AddAttributeError(filter.path, "Invalid cost filter", refusal.Error())
		}
	}
}

// askAbout is the API's answer about a CQL filter, asked for once a run.
func askAbout(ctx context.Context, client *costnative.Client, answers *session.FilterAnswers, text string) session.FilterAnswer {
	return answers.About(ctx, text, func(ctx context.Context) (session.FilterAnswer, bool) {
		answer, err := translated(ctx, client, text)
		return answer, err == nil
	})
}

// documentOf is the JSON the API stores for a CQL filter, empty for one it refuses, or why it gave no answer.
func documentOf(ctx context.Context, client *costnative.Client, answers *session.FilterAnswers, text string) (string, error) {
	var failed error
	answer, answered := answers.Needed(ctx, text, func(ctx context.Context) (answer session.FilterAnswer, answered bool) {
		answer, failed = translated(ctx, client, text)
		return answer, failed == nil
	})
	if !answered {
		return "", failed
	}
	return answer.Document, nil
}

// translated is what the API says about a CQL filter, or the error of an answer that says nothing about it.
func translated(ctx context.Context, client *costnative.Client, text string) (session.FilterAnswer, error) {
	answer, err := client.TranslateCostFilter(ctx, costnative.TranslateCostFilterRequest{Filter: &text})
	switch {
	case isRefusedFilter(err):
		return session.FilterAnswer{Refusal: err}, nil
	case err != nil:
		return session.FilterAnswer{}, err
	case answer.Filter == nil:
		return session.FilterAnswer{}, nil
	}
	return session.FilterAnswer{Document: *answer.Filter}, nil
}

// keepFilters plans the filter the state holds wherever the configured one at paths says the same in other words, as
// after an import, which can only read the API's JSON for a filter written as CQL. Terraform takes the prior value
// for a configured one while both are set.
//
// The plan an apply makes must come out as the first one did, so nothing here rests on what the API happened to
// answer: a CQL filter beside the held JSON is always asked about, and without an answer the plan stops. A new CQL
// text in place of another is planned as written and not compared.
func keepFilters(
	ctx context.Context, client *costnative.Client, answers *session.FilterAnswers, paths []path.Expression,
	req *resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse,
) {
	if client == nil || len(paths) == 0 || req.Plan.Raw.IsNull() || req.State.Raw.IsNull() {
		return
	}
	record := getFilterRecord(ctx, req.Private, &resp.Diagnostics)
	known := func(text string) string {
		if !isCQL(text) {
			return text
		}
		return record[filterKey(text)]
	}
	for _, filter := range configuredFilters(ctx, paths, *req, &resp.Diagnostics) {
		var held types.String
		// A list that grew has no element there in the state.
		if diags := req.State.GetAttribute(ctx, filter.path, &held); diags.HasError() || held.ValueString() == "" {
			continue
		}
		stored, meant := known(held.ValueString()), known(filter.text)
		if held.ValueString() == filter.text || stored == "" {
			continue
		}
		if meant == "" && !isCQL(held.ValueString()) {
			var err error
			if meant, err = documentOf(ctx, client, answers, filter.text); err != nil {
				resp.Diagnostics.AddAttributeError(filter.path, "Cost filter not compared",
					"The object holds this filter as JSON, as after an import, and the API did not say whether the configured text means the "+
						"same: "+err.Error()+". The object was not changed. Run it again.")
				continue
			}
		}
		if meant != "" && sameFilter(meant, stored) {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, filter.path, held)...)
		}
	}
	req.Plan = resp.Plan
}

// Written out, because only the SDK copy imports net/http.
const statusBadRequest = 400

// isRefusedFilter reports whether err is the API's 400, which carries a code. One without a code came
// from something in front of the API and says nothing about the filter.
func isRefusedFilter(err error) bool {
	var refused *costnative.CostnativeError
	return errors.As(err, &refused) && refused.Status == statusBadRequest && refused.Code != ""
}

type writtenFilter struct {
	path path.Path
	text string
}

// configuredFilters is each filter the configuration holds at paths.
func configuredFilters(
	ctx context.Context, paths []path.Expression, req resource.ModifyPlanRequest, diags *diag.Diagnostics,
) []writtenFilter {
	var filters []writtenFilter
	for _, expression := range paths {
		matched, d := req.Config.PathMatches(ctx, expression)
		diags.Append(d...)
		for _, p := range matched {
			// A null or unknown parent, such as an absent rule list, is answered as its own path.
			if !expression.Matches(p) {
				continue
			}
			var filter types.String
			diags.Append(req.Config.GetAttribute(ctx, p, &filter)...)
			if !filter.IsNull() && !filter.IsUnknown() {
				filters = append(filters, writtenFilter{p, filter.ValueString()})
			}
		}
	}
	return filters
}
