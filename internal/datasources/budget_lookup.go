package datasources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var budgetLookup = lookupKind{
	typeName: "budget", noun: "budget", nouns: "budgets", idPrefix: "bud_",
	capability: costnative.APITokenCapabilityViewBudgets, workspace: true,
	note: " It also reads where the current period stands, which counts cost and so needs `viewCosts` too.",
	extra: map[string]schema.Attribute{
		"status": schema.StringAttribute{
			Computed: true,
			Description: "Where the current period stands: `onTrack`, `atRisk` when the spend runs ahead of the period's " +
				"amount prorated over its days, `over` once it passes the whole amount, `notStarted` before the first period, " +
				"`ended` after the last one, or `unknown` when there is no spend to compare.",
		},
		"current_spend": schema.StringAttribute{
			Computed: true,
			Description: "Spend so far in the current period, as an exact decimal string; for a usage budget, the quantity " +
				"in its unit. Null unless `spend_availability` is `computed`.",
		},
		"used_percent": schema.Float64Attribute{
			Computed: true,
			Description: "`current_spend` in percent of the current period's whole amount. Null when the spend is, and when " +
				"no period holds today.",
		},
		"spend_availability": schema.StringAttribute{
			Computed: true,
			Description: "Whether the spend is known. Only `computed` comes with a `current_spend`. `unavailable` means the " +
				"budget's cost report or segment is gone, `outsidePlan` that the period is older than the cost history of " +
				"your plan, `noUsage` that a usage budget found nothing in its unit, and `restricted` that the token does " +
				"not hold `viewCosts` on the workspace.",
		},
		"unconverted": schema.ListNestedAttribute{
			Computed: true,
			Description: "Cost of the period in other billing currencies that no exchange rate converts. No other figure " +
				"counts it, so a budget can read `onTrack` while this cost puts it over.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"currency": schema.StringAttribute{
						Computed:    true,
						Description: "Currency of the cost, as an ISO 4217 code.",
					},
					"amount": schema.StringAttribute{
						Computed:    true,
						Description: "Cost in that currency so far in the current period, as an exact decimal string.",
					},
				},
			},
		},
		"history_start_date": schema.StringAttribute{
			Computed: true,
			Description: "The first day your plan lets you read (YYYY-MM-DD), when the current period began before it. The " +
				"spend counts from that day. Null when the whole period was read.",
		},
	},
	byID: byID((*costnative.Client).GetBudget, budgetFound),
	byName: func(ctx context.Context, c *costnative.Client, workspace, name string) ([]found, error) {
		return named(name, c.AllBudgets(ctx, costnative.ListBudgetsParams{WorkspaceID: workspace, Search: name}), budgetFound)
	},
}

var unconvertedType = types.ObjectType{AttrTypes: map[string]attr.Type{"currency": types.StringType, "amount": types.StringType}}

func budgetFound(b costnative.Budget) found {
	unconverted := make([]attr.Value, len(b.Unconverted))
	for i, cost := range b.Unconverted {
		unconverted[i] = types.ObjectValueMust(unconvertedType.AttrTypes, map[string]attr.Value{
			"currency": types.StringValue(cost.Currency), "amount": decimalValue(cost.Amount),
		})
	}
	return found{id: b.ID, name: types.StringValue(b.Name), workspaceID: b.WorkspaceID, extra: map[string]attr.Value{
		"status":             types.StringValue(string(b.Status)),
		"current_spend":      optionalDecimal(b.CurrentSpend),
		"used_percent":       types.Float64PointerValue(b.UsedPercent),
		"spend_availability": types.StringValue(string(b.SpendAvailability)),
		"unconverted":        types.ListValueMust(unconvertedType, unconverted),
		"history_start_date": types.StringPointerValue(b.HistoryStartDate),
	}}
}
