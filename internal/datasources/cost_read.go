package datasources

import (
	"context"
	"fmt"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	// costPageSize is the most rows the API answers at once.
	costPageSize = 5000
	// costRowsPaged is the last row its pages reach.
	costRowsPaged = 100_000
	// costReadAttempts bounds how often a read starts over because a sync changed the data between two pages.
	costReadAttempts = 3
)

// costScopeAttributes are the window and the filters both cost reads take.
func costScopeAttributes() map[string]schema.Attribute {
	day := func(which, other string, checks ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{
			Optional: true,
			Computed: true,
			Description: which + " day of the window (YYYY-MM-DD), set together with `" + other + "`. Left out, the day " +
				"the window of `date_range` stands for.",
			Validators: append([]validator.String{validators.Date(), stringvalidator.AlsoRequires(path.MatchRoot(other))}, checks...),
		}
	}
	return map[string]schema.Attribute{
		"date_range": schema.StringAttribute{
			Optional: true,
			Description: "The window by name, such as `lastMonth`, in place of `start_date` and `end_date`. A window that runs " +
				"to today moves with the day. Without it and without the dates the read covers `last30Days`.",
			Validators: []validator.String{
				oneOf(validators.RelativeDateRanges()...),
				stringvalidator.ConflictsWith(path.MatchRoot("start_date"), path.MatchRoot("end_date")),
			},
		},
		"start_date": day("First", "end_date"),
		"end_date":   day("Last", "start_date", validators.NotBefore("start_date")),
		"connection_ids": schema.SetAttribute{
			Optional:    true,
			ElementType: types.StringType,
			Description: "Only the cost of these connections (prv_...), at most 100. Every connection the token reads when omitted.",
			Validators: []validator.Set{
				setvalidator.SizeBetween(1, 100),
				setvalidator.NoNullValues(),
				setvalidator.ValueStringsAre(validators.TokenPrefix("prv_")),
			},
		},
		"filter": schema.StringAttribute{
			Optional:    true,
			Description: "Cost filter expression.",
			Validators:  []validator.String{stringvalidator.ConflictsWith(path.MatchRoot("saved_filter_id"))},
		},
		"saved_filter_id": schema.StringAttribute{
			Optional: true,
			Description: "ID of a saved filter (flt_...) of the workspace to read through, in place of `filter`. It needs a " +
				"workspace, and a token with `viewCostReports`.",
			Validators: []validator.String{validators.TokenPrefix("flt_")},
		},
		"history_start_date": schema.StringAttribute{
			Computed: true,
			Description: "The first day your plan lets you read (YYYY-MM-DD), when the window began before it. Every figure " +
				"counts from that day. Null when the whole window was read.",
		},
	}
}

// tooManyRows is a read whose rows reach past the last page.
type tooManyRows int

func (e tooManyRows) Error() string {
	return fmt.Sprintf("The read has %d rows and at most %d can be read. Use a coarser granularity, fewer group_by entries or a "+
		"shorter window, or set limit to keep the first rows.", int(e), costRowsPaged)
}

// readCosts reads every page of a cost read, or its first rows up to atMost when that is not zero. The rows are those of
// one state of the data: when a sync changes it between two pages, the read starts over.
func readCosts(ctx context.Context, client *costnative.Client, params costnative.QueryCostsParams, atMost int) (*costnative.CostData, error) {
	for attempt := 1; ; attempt++ {
		read, err := readCostPages(ctx, client, params, atMost)
		if params.DataVersion = ""; err == nil || !costnative.IsConflict(err) || attempt == costReadAttempts {
			return read, err
		}
	}
}

func readCostPages(ctx context.Context, client *costnative.Client, params costnative.QueryCostsParams, atMost int) (*costnative.CostData, error) {
	params.Limit = costPageSize
	if atMost > 0 {
		params.Limit = min(atMost, costPageSize)
	}
	read, err := client.QueryCosts(ctx, params)
	if err != nil {
		return nil, err
	}
	wanted := read.Meta.TotalRowCount
	if atMost > 0 {
		wanted = min(wanted, atMost)
	}
	if wanted > costRowsPaged {
		return nil, tooManyRows(wanted)
	}
	params.DataVersion = read.Meta.DataVersion
	// A named window, or none, is resolved on the day a page is asked for, and the version says nothing of a midnight
	// that passed between two pages.
	params.DateRange, params.StartDate, params.EndDate = "", read.Meta.StartDate, read.Meta.EndDate
	last := read
	for params.Page = 2; len(read.Data) < wanted && last.Links.HasNextPage() && len(last.Data) > 0; params.Page++ {
		if last, err = client.QueryCosts(ctx, params); err != nil {
			return nil, err
		}
		read.Data = append(read.Data, last.Data...)
	}
	if atMost > 0 && len(read.Data) > atMost {
		read.Data = read.Data[:atMost]
	}
	return read, nil
}
