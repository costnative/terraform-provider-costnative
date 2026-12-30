package resources

import (
	"context"
	"fmt"
	"regexp"
	"slices"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                     = &NotificationChannelResource{}
	_ resource.ResourceWithConfigure        = &NotificationChannelResource{}
	_ resource.ResourceWithModifyPlan       = &NotificationChannelResource{}
	_ resource.ResourceWithImportState      = &NotificationChannelResource{}
	_ resource.ResourceWithConfigValidators = &NotificationChannelResource{}
)

// maxRecipients is how many addresses the API sends one channel's email to.
const maxRecipients = 25

// oneAddress is one address, as the API takes in each entry of the recipients.
var oneAddress = regexp.MustCompile(`^[^\s,;]+@[^\s,;]+$`)

// webhookEvents are the events a webhook can ask for. The API refuses cost_alert_not_evaluated here: only the channels
// of the alert that was not evaluated are told.
var webhookEvents = []costnative.EventType{
	costnative.EventTypeCostAlert, costnative.EventTypeCostAlertRecovered, costnative.EventTypeBudgetAlert,
	costnative.EventTypeAnomaly, costnative.EventTypeAnomalyStatus, costnative.EventTypeCommitmentExpiry,
	costnative.EventTypeCreditRunway, costnative.EventTypeConnectionStale, costnative.EventTypeConnectionImported,
	costnative.EventTypeConnectionHealth, costnative.EventTypeSavingsFindingStatus, costnative.EventTypeTrackedSpendAbovePlan,
	costnative.EventTypeSubscriptionStatus,
}

type NotificationChannelResource struct {
	managed
}

type NotificationChannelResourceModel struct {
	ID                     types.String         `tfsdk:"id"`
	Name                   types.String         `tfsdk:"name"`
	Email                  *emailChannelModel   `tfsdk:"email"`
	Slack                  *chatChannelModel    `tfsdk:"slack"`
	Teams                  *chatChannelModel    `tfsdk:"teams"`
	Webhook                *webhookChannelModel `tfsdk:"webhook"`
	GeneratedSigningSecret types.String         `tfsdk:"generated_signing_secret"`
	IsEnabled              types.Bool           `tfsdk:"is_enabled"`
	CreatedAt              types.String         `tfsdk:"created_at"`
}

type emailChannelModel struct {
	Recipients types.Set `tfsdk:"recipients"`
}

type chatChannelModel struct {
	WebhookURL types.String `tfsdk:"webhook_url"`
}

type webhookChannelModel struct {
	URL           types.String `tfsdk:"url"`
	SigningSecret types.String `tfsdk:"signing_secret"`
	EventTypes    types.Set    `tfsdk:"event_types"`
}

func NewNotificationChannelResource() resource.Resource {
	return &NotificationChannelResource{managed{name: "notification_channel", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityCreateNotificationChannel},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewUsers},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateNotificationChannel},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityDeleteNotificationChannel},
	}}}
}

func (r *NotificationChannelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	kindChange := []planmodifier.Object{objectplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.ObjectRequest, resp *objectplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = req.PlanValue.IsNull() != req.StateValue.IsNull()
		},
		"Another kind of channel replaces it.", "Another kind of channel replaces it.",
	)}
	resp.Schema = schema.Schema{
		Description: "Manages a notification channel: the email addresses, the Slack or Microsoft Teams channel or the " +
			"webhook that budgets, cost alerts, anomalies and scheduled reports are sent to. Set exactly one of " +
			"`email`, `slack`, `teams` and `webhook`. " +
			r.needs.sentence() +
			" A Slack channel added with Add to Slack is renamed and deleted in the console and cannot be imported: read " +
			"it with the `costnative_notification_channel` data source. The API never returns a webhook URL or a signing secret, so Terraform keeps what it applied and " +
			"cannot see one changed in the console, only a signing secret that was removed. After an import both are " +
			"unset, and the next apply sends the configuration's. The state holds them in plain text: keep it in an encrypted " +
			"backend with restricted access.",
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("Notification channel ID (app_...)."),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the channel, at most 200 characters.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 200)},
			},
			"email": schema.SingleNestedAttribute{
				Optional:      true,
				Description:   "Sends email. Another kind of channel replaces the resource.",
				PlanModifiers: kindChange,
				Attributes: map[string]schema.Attribute{
					"recipients": schema.SetAttribute{
						Required:    true,
						ElementType: types.StringType,
						Description: "The addresses it sends to, 1 to 25.",
						Validators: []validator.Set{
							setvalidator.SizeBetween(1, maxRecipients),
							setvalidator.ValueStringsAre(stringvalidator.RegexMatches(oneAddress, "must be one email address")),
							validators.DistinctIgnoringCase(),
						},
					},
				},
			},
			"slack": schema.SingleNestedAttribute{
				Optional:      true,
				Description:   "Posts to a Slack channel. Another kind of channel replaces the resource.",
				PlanModifiers: kindChange,
				Attributes: map[string]schema.Attribute{
					"webhook_url": webhookAddress("The URL of the Slack incoming webhook."),
				},
			},
			"teams": schema.SingleNestedAttribute{
				Optional:      true,
				Description:   "Posts to a Microsoft Teams channel. Another kind of channel replaces the resource.",
				PlanModifiers: kindChange,
				Attributes: map[string]schema.Attribute{
					"webhook_url": webhookAddress("The URL of the Teams workflow or webhook."),
				},
			},
			"webhook": schema.SingleNestedAttribute{
				Optional:      true,
				Description:   "Sends signed JSON to an endpoint of yours. Another kind of channel replaces the resource.",
				PlanModifiers: kindChange,
				Attributes: map[string]schema.Attribute{
					"url": webhookAddress("The public HTTPS address it sends to. Sensitive because a path often carries a token."),
					"signing_secret": schema.StringAttribute{
						Optional:  true,
						Sensitive: true,
						Description: "The secret that signs each delivery: whsec_ followed by the padded base64 of 24 to 64 " +
							"random bytes. Without one Costnative generates it, in `generated_signing_secret`. Removing a " +
							"secret set here turns signing off.",
						Validators: []validator.String{validators.SigningSecret()},
					},
					"event_types": schema.SetAttribute{
						Optional:    true,
						ElementType: types.StringType,
						Description: "What it is sent without an alert, a budget or a workspace naming it: any of " +
							spelled(webhookEvents) + ". Remove it to send none of them.",
						Validators: []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(oneOf(webhookEvents...))},
					},
				},
			},
			"generated_signing_secret": schema.StringAttribute{
				Computed:  true,
				Sensitive: true,
				Description: "The signing secret Costnative generated for a webhook created without one. Check each " +
					"delivery's webhook-signature with it. The API answers it once, at creation, and Terraform " +
					"keeps it from then on. Null for every other channel, for a webhook that has or had a " +
					"`signing_secret`, and after an import.",
				PlanModifiers: []planmodifier.String{keepGeneratedSigningSecret{}},
			},
			"is_enabled": schema.BoolAttribute{
				Computed:      true,
				Description:   "Whether the channel delivers.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func webhookAddress(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Required:    true,
		Sensitive:   true,
		Description: description,
		Validators:  []validator.String{validators.HTTPSAddress()},
	}
}

func (r *NotificationChannelResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{resourcevalidator.ExactlyOneOf(
		path.MatchRoot("email"), path.MatchRoot("slack"), path.MatchRoot("teams"), path.MatchRoot("webhook"),
	)}
}

func (r *NotificationChannelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan NotificationChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var answer costnative.ResponseInfo
	channel, err := r.client.CreateNotificationChannel(ctx, plan.create(), costnative.ResponseInto(&answer))
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create notification channel", err)
		return
	}

	mapChannelToModel(channel, &plan)
	var generated *string
	if channel.Webhook != nil {
		generated = channel.Webhook.SigningSecret
	}
	plan.GeneratedSigningSecret = types.StringPointerValue(generated)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, channel.ETag)...)
	if plan.Webhook != nil && plan.Webhook.SigningSecret.IsNull() && generated == nil {
		// The channel exists and signs with a secret nobody can read. An error rather than a warning
		// leaves it tainted, so the next apply replaces it instead of keeping it unverifiable.
		reason := ""
		if answer.IsReplayed {
			reason = ": the create was retried and the API answered with its replay of the first attempt, which " +
				"never repeats a secret"
		}
		resp.Diagnostics.AddAttributeError(path.Root("generated_signing_secret"), "Signing secret not returned",
			"Costnative created webhook channel "+channel.ID+" and generated its signing secret, but the answer did not "+
				"carry it"+reason+". Deliveries are signed with a secret Terraform cannot read, so the channel is "+
				"tainted and the next apply replaces it. Set webhook.signing_secret to a secret of your own, so it "+
				"never depends on the create's answer.")
	}
}

func (r *NotificationChannelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state NotificationChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	channel, err := r.client.GetNotificationChannel(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read notification channel", err)
		return
	}

	if channel.IsReadOnly {
		resp.Diagnostics.AddError("Notification channel is managed in Slack",
			fmt.Sprintf("%s (%q) was added with Add to Slack, so it is renamed and deleted in the console and Terraform "+
				"cannot manage it. Read it with the costnative_notification_channel data source, or create a channel "+
				"with slack.webhook_url.", channel.ID, channel.Name))
		return
	}

	mapChannelToModel(channel, &state)
	state.takeSettings(channel)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, channel.ETag)...)
}

func (r *NotificationChannelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state NotificationChannelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	channel, err := r.client.UpdateNotificationChannel(ctx, state.ID.ValueString(), channelChanges(plan, state),
		ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Notification channel", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update notification channel", err)
		return
	}

	mapChannelToModel(channel, &plan)
	if plan.GeneratedSigningSecret.IsUnknown() {
		plan.GeneratedSigningSecret = generatedSecretAfterUpdate(state.GeneratedSigningSecret, state.signingSecret(), plan.signingSecret())
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, channel.ETag)...)
}

func (r *NotificationChannelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state NotificationChannelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteNotificationChannel(ctx, state.ID.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) || changedOutsideTerraform(err, &resp.Diagnostics, "Notification channel", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete notification channel", err)
	}
}

func (r *NotificationChannelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, channelIDPrefix)
}

// create is the channel as a create sends it: its name and the settings of its one kind.
func (m NotificationChannelResourceModel) create() costnative.CreateNotificationChannelRequest {
	input := costnative.CreateNotificationChannelRequest{Name: m.Name.ValueString()}
	switch {
	case m.Email != nil:
		input.Email = &costnative.EmailChannelRequest{Recipients: stringsOf(m.Email.Recipients)}
	case m.Slack != nil:
		input.Slack = &costnative.SlackChannelRequest{WebhookURL: m.Slack.WebhookURL.ValueString()}
	case m.Teams != nil:
		input.Teams = &costnative.TeamsChannelRequest{WebhookURL: m.Teams.WebhookURL.ValueString()}
	case m.Webhook != nil:
		input.Webhook = &costnative.WebhookChannelRequest{
			URL:           m.Webhook.URL.ValueString(),
			SigningSecret: knownString(m.Webhook.SigningSecret),
			EventTypes:    eventTypes(m.Webhook.EventTypes),
		}
	}
	return input
}

// channelChanges is what an update sends: the name and each setting that changed. The API keeps every
// setting an update leaves out, so a signing secret that left the configuration is sent as null and its event types as an empty list.
func channelChanges(plan, state NotificationChannelResourceModel) costnative.UpdateNotificationChannelRequest {
	input := costnative.UpdateNotificationChannelRequest{Name: changed(plan.Name, state.Name, knownString(plan.Name))}
	switch {
	case plan.Email != nil && state.Email != nil:
		if !plan.Email.Recipients.Equal(state.Email.Recipients) {
			input.Email = costnative.Value(costnative.UpdateEmailChannelRequest{
				Recipients: costnative.Ptr(stringsOf(plan.Email.Recipients)),
			})
		}
	case plan.Slack != nil && state.Slack != nil:
		if !plan.Slack.WebhookURL.Equal(state.Slack.WebhookURL) {
			input.Slack = costnative.Value(costnative.UpdateSlackChannelRequest{WebhookURL: knownString(plan.Slack.WebhookURL)})
		}
	case plan.Teams != nil && state.Teams != nil:
		if !plan.Teams.WebhookURL.Equal(state.Teams.WebhookURL) {
			input.Teams = costnative.Value(costnative.UpdateTeamsChannelRequest{WebhookURL: knownString(plan.Teams.WebhookURL)})
		}
	case plan.Webhook != nil && state.Webhook != nil:
		webhook := costnative.UpdateWebhookChannelRequest{
			URL: changed(plan.Webhook.URL, state.Webhook.URL, knownString(plan.Webhook.URL)),
		}
		secretChanges := !plan.Webhook.SigningSecret.Equal(state.Webhook.SigningSecret)
		if secretChanges {
			webhook.SigningSecret = orNull(knownString(plan.Webhook.SigningSecret))
		}
		eventsChange := !plan.Webhook.EventTypes.Equal(state.Webhook.EventTypes)
		if eventsChange {
			webhook.EventTypes = orEmpty(eventTypes(plan.Webhook.EventTypes))
		}
		if webhook.URL != nil || secretChanges || eventsChange {
			input.Webhook = costnative.Value(webhook)
		}
	}
	return input
}

func (m NotificationChannelResourceModel) signingSecret() types.String {
	if m.Webhook == nil {
		return types.StringNull()
	}
	return m.Webhook.SigningSecret
}

// takeSettings records the settings a read answers. It answers no address and no secret, so the state
// keeps those that were applied. An import has none, and only names the kind, so that the next apply
// writes the configuration's in place.
func (m *NotificationChannelResourceModel) takeSettings(channel *costnative.NotificationChannel) {
	switch {
	case channel.Email != nil:
		m.Email = &emailChannelModel{Recipients: setOfStrings(channel.Email.Recipients)}
	case channel.Slack != nil:
		if m.Slack == nil {
			m.Slack = &chatChannelModel{WebhookURL: types.StringNull()}
		}
	case channel.Teams != nil:
		if m.Teams == nil {
			m.Teams = &chatChannelModel{WebhookURL: types.StringNull()}
		}
	case channel.Webhook != nil:
		if m.Webhook == nil {
			m.Webhook = &webhookChannelModel{URL: types.StringNull(), SigningSecret: types.StringNull()}
		}
		if !channel.Webhook.HasSigningSecret {
			m.Webhook.SigningSecret, m.GeneratedSigningSecret = types.StringNull(), types.StringNull()
		}
		m.Webhook.EventTypes = setOfStrings(enumTexts(channel.Webhook.EventTypes))
	}
}

// eventTypes are the events a webhook is sent, nil while the configuration names none.
func eventTypes(events types.Set) *[]costnative.EventType {
	if events.IsNull() || events.IsUnknown() {
		return nil
	}
	names := stringsOf(events)
	sent := make([]costnative.EventType, len(names))
	for i, name := range names {
		sent[i] = costnative.EventType(name)
	}
	return &sent
}

func stringsOf(set types.Set) []string {
	texts := make([]string, 0, len(set.Elements()))
	for _, element := range set.Elements() {
		if text, ok := element.(types.String); ok {
			texts = append(texts, text.ValueString())
		}
	}
	slices.Sort(texts)
	return texts
}

// mapChannelToModel sets everything the API reports except the settings of the channel's kind.
func mapChannelToModel(channel *costnative.NotificationChannel, model *NotificationChannelResourceModel) {
	model.ID = types.StringValue(channel.ID)
	model.Name = types.StringValue(channel.Name)
	model.IsEnabled = types.BoolValue(channel.IsEnabled)
	model.CreatedAt = timeText(channel.CreatedAt)
}

// generatedSecretAfterUpdate is what an update leaves of the signing secret the API generated at create:
// kept while the configuration names no secret, gone once it names one, which signs in its place, or
// removes one, which turns signing off.
func generatedSecretAfterUpdate(generated, applied, planned types.String) types.String {
	if !applied.IsNull() || !planned.IsNull() {
		return types.StringNull()
	}
	return generated
}

// keepGeneratedSigningSecret plans the signing secret an update leaves, so a plan that changes
// nothing about the secret shows no change to it. A create, or a configuration not yet known,
// leaves it unknown.
type keepGeneratedSigningSecret struct{}

func (keepGeneratedSigningSecret) Description(context.Context) string {
	return "Keeps the generated signing secret while the configuration names no secret of its own."
}

func (m keepGeneratedSigningSecret) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (keepGeneratedSigningSecret) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}
	secret := path.Root("webhook").AtName("signing_secret")
	var applied, planned types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, secret, &applied)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, secret, &planned)...)
	if resp.Diagnostics.HasError() || planned.IsUnknown() {
		return
	}
	// Another kind of channel is a new one, whose secret only its create answers.
	var webhookBefore, webhookAfter types.Object
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("webhook"), &webhookBefore)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("webhook"), &webhookAfter)...)
	if resp.Diagnostics.HasError() || webhookBefore.IsNull() != webhookAfter.IsNull() {
		return
	}
	resp.PlanValue = generatedSecretAfterUpdate(req.StateValue, applied, planned)
}
