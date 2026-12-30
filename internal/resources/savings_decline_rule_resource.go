package resources

import (
	"context"
	"slices"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &SavingsDeclineRuleResource{}
	_ resource.ResourceWithConfigure   = &SavingsDeclineRuleResource{}
	_ resource.ResourceWithModifyPlan  = &SavingsDeclineRuleResource{}
	_ resource.ResourceWithImportState = &SavingsDeclineRuleResource{}
)

// savingsSavingsDeclineRuleIDPrefix is what the ID of a decline rule starts with.
const savingsSavingsDeclineRuleIDPrefix = "sdr_"

// The API's limits on a decline rule's texts.
const (
	savingsDeclineRuleMaxTypeLength    = 200
	savingsDeclineRuleMaxAccountLength = 200
	savingsDeclineRuleMaxReasonLength  = 1000
)

type SavingsDeclineRuleResource struct {
	managed
}

type SavingsDeclineRuleResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	WorkspaceID        types.String `tfsdk:"workspace_id"`
	Source             types.String `tfsdk:"source"`
	RecommendationType types.String `tfsdk:"recommendation_type"`
	AccountID          types.String `tfsdk:"account_id"`
	Reason             types.String `tfsdk:"reason"`
	EndDate            types.String `tfsdk:"end_date"`
	CreatedAt          types.String `tfsdk:"created_at"`
}

// generatedSavingsFindingSources are the sources a rule can name: the API refuses the two whose savings findings
// a person writes.
var generatedSavingsFindingSources = slices.DeleteFunc(slices.Clone(savingsFindingSources), func(source costnative.SavingsFindingSource) bool {
	return source == costnative.SavingsFindingSourceManual || source == costnative.SavingsFindingSourceCurated
})

func NewSavingsDeclineRuleResource() resource.Resource {
	return &SavingsDeclineRuleResource{managed{name: "savings_decline_rule", needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityRespondToSavingsFinding},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewSavingsFindings},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityRespondToSavingsFinding},
	}}}
}

func (r *SavingsDeclineRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replaced := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		Description: "Manages a savings decline rule: every savings finding of one source and recommendation type is declined, in one " +
			"account or in the whole workspace, the open ones when the rule is created and new ones as they arrive. A rule cannot be " +
			"changed, so another value of any attribute replaces it, and destroying it opens its savings findings again. A workspace " +
			"holds at most 50 rules. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Savings decline rule ID (sdr_...)."),
			"workspace_id": workspaceIDAttribute(),
			"source": schema.StringAttribute{
				Required: true,
				Description: "The source whose savings findings the rule declines, as a savings finding names it: one of " +
					spelled(generatedSavingsFindingSources) + ". Another source replaces the rule.",
				PlanModifiers: replaced,
				Validators:    []validator.String{oneOf(generatedSavingsFindingSources...)},
			},
			"recommendation_type": schema.StringAttribute{
				Required: true,
				Description: "What the source calls the recommendation, as a savings finding's recommendation_type names it, at most 200 " +
					"characters. Another type replaces the rule.",
				PlanModifiers: replaced,
				Validators:    []validator.String{validators.UTF16LengthBetween(1, savingsDeclineRuleMaxTypeLength)},
			},
			"account_id": schema.StringAttribute{
				Optional: true,
				Description: "The provider account, subscription, project or cluster whose savings findings the rule declines, as a savings " +
					"finding names its account, compared ignoring case, at most 200 characters. Every account without it. Another account " +
					"replaces the rule.",
				PlanModifiers: replaced,
				Validators:    []validator.String{validators.UTF16LengthBetween(1, savingsDeclineRuleMaxAccountLength)},
			},
			"reason": schema.StringAttribute{
				Required: true,
				Description: "Why these savings findings are declined, which each of them shows, at most 1,000 characters. Another reason " +
					"replaces the rule.",
				PlanModifiers: replaced,
				Validators:    []validator.String{validators.UTF16LengthBetween(1, savingsDeclineRuleMaxReasonLength)},
			},
			"end_date": schema.StringAttribute{
				Optional: true,
				Description: "The last day the rule stands, itself included, as YYYY-MM-DD in the workspace's time zone, today or later " +
					"when the rule is created. After it the rule stays and declines nothing. Without it the rule does not end. Another " +
					"day replaces the rule.",
				PlanModifiers: replaced,
				Validators:    []validator.String{validators.Date()},
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *SavingsDeclineRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SavingsDeclineRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.client.CreateSavingsDeclineRule(ctx, costnative.CreateSavingsDeclineRuleRequest{
		WorkspaceID:        workspaceID,
		Source:             costnative.SavingsFindingSource(plan.Source.ValueString()),
		RecommendationType: plan.RecommendationType.ValueString(),
		AccountID:          knownString(plan.AccountID),
		Reason:             plan.Reason.ValueString(),
		EndDate:            knownString(plan.EndDate),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create savings decline rule", err)
		return
	}

	mapSavingsDeclineRuleToModel(rule, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *SavingsDeclineRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SavingsDeclineRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.client.GetSavingsDeclineRule(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read savings decline rule", err)
		return
	}

	mapSavingsDeclineRuleToModel(rule, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Update sends nothing: the API changes no rule, so every attribute replaces it and Terraform plans no update.
func (r *SavingsDeclineRuleResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("A savings decline rule cannot be changed", "This is a bug in the provider: a change replaces the rule.")
}

func (r *SavingsDeclineRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SavingsDeclineRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteSavingsDeclineRule(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete savings decline rule", err)
	}
}

func (r *SavingsDeclineRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, savingsSavingsDeclineRuleIDPrefix)
}

func mapSavingsDeclineRuleToModel(rule *costnative.SavingsDeclineRule, model *SavingsDeclineRuleResourceModel) {
	model.ID = types.StringValue(rule.ID)
	model.WorkspaceID = types.StringValue(rule.WorkspaceID)
	model.Source = types.StringValue(string(rule.Source))
	model.RecommendationType = sameTrimmed(model.RecommendationType, rule.RecommendationType)
	model.AccountID = sameOptionalTrimmed(model.AccountID, rule.AccountID)
	model.Reason = sameTrimmed(model.Reason, rule.Reason)
	model.EndDate = optionalString(rule.EndDate)
	model.CreatedAt = timeText(rule.CreatedAt)
}
