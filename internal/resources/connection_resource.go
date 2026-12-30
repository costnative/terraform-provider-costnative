package resources

import (
	"context"
	"reflect"
	"regexp"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &ConnectionResource{}
	_ resource.ResourceWithConfigure      = &ConnectionResource{}
	_ resource.ResourceWithModifyPlan     = &ConnectionResource{}
	_ resource.ResourceWithImportState    = &ConnectionResource{}
	_ resource.ResourceWithValidateConfig = &ConnectionResource{}
)

type ConnectionResource struct {
	managed
}

type ConnectionResourceModel struct {
	ID                     types.String `tfsdk:"id"`
	ProviderKey            types.String `tfsdk:"provider_key"`
	Name                   types.String `tfsdk:"name"`
	Description            types.String `tfsdk:"description"`
	AuthenticationMethod   types.String `tfsdk:"authentication_method"`
	Credentials            types.Map    `tfsdk:"credentials"`
	SecretCredentials      types.Map    `tfsdk:"secret_credentials"`
	Settings               types.Map    `tfsdk:"settings"`
	CustomProvider         types.Object `tfsdk:"custom_provider"`
	AccountID              types.String `tfsdk:"account_id"`
	SyncIntervalMinutes    types.Int64  `tfsdk:"sync_interval_minutes"`
	IsAutomaticSyncEnabled types.Bool   `tfsdk:"is_automatic_sync_enabled"`
	CollectHourly          types.Bool   `tfsdk:"collect_hourly"`
	RepeatsConnectedBill   types.Bool   `tfsdk:"repeats_connected_bill"`
	DeletionProtection     types.Bool   `tfsdk:"deletion_protection"`
	CreatedAt              types.String `tfsdk:"created_at"`
}

const connectionIDPrefix = "prv_"

func NewConnectionResource() resource.Resource {
	return &ConnectionResource{managed{name: "connection", erases: "the cost it has imported", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageConnections},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewConnections},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageConnections, costnative.APITokenCapabilityViewConnections},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageConnections, costnative.APITokenCapabilityViewConnections},
	}}}
}

func (r *ConnectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a connection: the account of a cloud or another vendor that Costnative collects cost from. " +
			"Destroying it erases the cost it has imported, which cannot be undone. A new connection reads back only as far as " +
			"your plan and the vendor allow. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("Connection ID."),
			"provider_key": schema.StringAttribute{
				Required: true,
				Description: "The vendor it connects, such as aws, azure, gcp or snowflake, as the Public API spells it. " +
					"Another vendor replaces the connection, which erases the cost it has imported.",
				Validators:    []validator.String{oneOf(validators.ProviderKeys()...)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "The connection's name. Another name keeps its ID and the cost it has collected.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 255), notBlankValidator{}},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "What the connection is for.",
				Validators:  []validator.String{validators.UTF16LengthAtMost(1000)},
			},
			"authentication_method": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.ConnectionAuthenticationMethodProviderDefault)),
				Description: "How Costnative signs in: providerDefault, the vendor's own way with the credentials below, or " +
					"federated, by the trust you gave the identity of `costnative_provider_trust_identity`, with no secret. " +
					"Defaults to providerDefault.",
				Validators: []validator.String{oneOf(costnative.ConnectionAuthenticationMethodProviderDefault, costnative.ConnectionAuthenticationMethodFederated)},
			},
			"credentials": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "What identifies the account, shown in every plan: role_arn for AWS; tenant_id and client_id for Azure; " +
					"billing_account_id, project_id and billing_dataset for GCP; for every other vendor, the fields its connect guide " +
					"lists that are not secret. A secret goes into secret_credentials. The API does not return them, so a change made " +
					"outside Terraform is not detected.",
				Validators: []validator.Map{mapvalidator.KeysAre(notASecretField{}, notTheMethod{})},
			},
			"secret_credentials": schema.MapAttribute{
				Optional:    true,
				Sensitive:   true,
				ElementType: types.StringType,
				Description: "The secrets Costnative signs in with, beside credentials: client_secret for an Azure connection without a " +
					"federated identity; admin_key for Anthropic (an Admin API key, or a Claude Enterprise Analytics API key), OpenAI, " +
					"Cursor and OpenRouter (a Management API key); for every other vendor, the secret fields its connect guide lists. " +
					"Plans hide them, but the Terraform state holds them in plaintext, so keep state in an encrypted backend with " +
					"restricted access.",
			},
			"settings": schema.MapAttribute{
				Optional:      true,
				ElementType:   types.StringType,
				PlanModifiers: []planmodifier.Map{keepExportNames{}},
				Description: "The settings of its vendor: export_bucket, export_bucket_region, export_prefix and export_name for an AWS FOCUS export (leave export_prefix or export_name out and the default is stored, or, for the bucket the connection already has, the one it holds), " +
					"carbon_export_name for the AWS carbon emissions Data Export beside it, bedrock_export_name for the AWS Bedrock caller Data Export beside it, container_split_export_name for the AWS container split export beside it, " +
					"carbon_dataset for a GCP Carbon Footprint export dataset, " +
					"cud_dataset for a GCP committed use discount metadata export dataset, " +
					"job_projects for the GCP projects whose BigQuery query jobs are read, as project:location pairs separated by commas, such as analytics-prod:US,etl-prod:europe-west3, " +
					"job_statements, true or false (the default), for whether the query text of one of those jobs can be read when someone opens it, " +
					"and billing_scope for an Azure connection that collects a billing scope instead of its subscriptions: billingAccounts/{enrollment} " +
					"for an Enterprise Agreement, or billingAccounts/{billing account id} or billingAccounts/{billing account id}/billingProfiles/{billing profile id} " +
					"for a Microsoft Customer Agreement. " +
					"Changing them updates the connection in place, and removing or emptying them clears them, except the prefix and name of an AWS export whose bucket stays.",
				// The API leaves a setting without a value out of its answer.
				Validators: []validator.Map{mapvalidator.ValueStringsAre(notBlankValidator{})},
			},
			"custom_provider": customProviderAttribute(),
			"account_id": schema.StringAttribute{
				Computed: true,
				Description: "The vendor's own ID of the account, which connecting it proves: the AWS account, the Azure tenant or the " +
					"GCP billing account. Null when none is known.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"sync_interval_minutes": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(1440),
				Description: "How often its cost is collected, in minutes: 60 to 10080 (once a week). Defaults to 1440 (once a day).",
				Validators:  []validator.Int64{int64validator.Between(60, 10080)},
			},
			"is_automatic_sync_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
				Description: "Whether Costnative collects its cost on its own, every sync_interval_minutes. When false, it does so only " +
					"when a sync is requested. Defaults to true.",
			},
			"collect_hourly": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Keep the connection's cost by the UTC hour for the last 62 days, as well as by the day. " +
					"Turning it on fills the past 62 days from the cost already collected. Only a gcp or aws " +
					"connection takes it, and an aws one delivers hours only when its export is hourly. Defaults to false.",
			},
			"repeats_connected_bill": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Leave the connection's estimate out of every total, budget and alert, because another " +
					"connection's bill carries the same spend. A report that filters on the connection or its provider " +
					"still shows it. Only a liteLlm connection takes it. Defaults to false.",
			},
			deletionProtection: deletionProtectionAttribute(r.erases),
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "When it was created.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// ValidateConfig refuses a field that is in both credential maps, because only one of its values could be sent.
func (r *ConnectionResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config ConnectionResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	secrets := config.SecretCredentials.Elements()
	for field := range config.Credentials.Elements() {
		if _, ok := secrets[field]; ok {
			resp.Diagnostics.AddAttributeError(path.Root("credentials"), "Credential given twice",
				field+" is in credentials and in secret_credentials. Keep it in one of them.")
		}
	}
}

// secretField is a credential field that holds a secret, by the names the vendors' fields have. A public
// key is none.
var secretField = regexp.MustCompile(`(?i)(^|_)(password|passphrase|secret|token|key)$`)

// notTheMethod refuses the key that named how the connection signs in before it had an attribute of its own.
type notTheMethod struct{}

func (notTheMethod) Description(context.Context) string {
	return "must not name authentication, which is authentication_method"
}

func (v notTheMethod) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (notTheMethod) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.ValueString() == "authentication" {
		resp.Diagnostics.AddAttributeError(req.Path, "Sign-in method among the credentials",
			"Remove authentication from credentials and set authentication_method = \"federated\" on the connection.")
	}
}

// notASecretField refuses the name of a secret in the map a plan shows.
type notASecretField struct{}

func (notASecretField) Description(context.Context) string {
	return "must not name a secret, which belongs in secret_credentials"
}

func (v notASecretField) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (notASecretField) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	field := req.ConfigValue.ValueString()
	if secretField.MatchString(field) && field != "public_key" {
		resp.Diagnostics.AddAttributeError(req.Path, "Secret in credentials",
			field+" is a secret, and plans show credentials. Move it to secret_credentials.")
	}
}

// signInFields is what the connection signs in with: both credential maps as the API takes them, in one.
func signInFields(ctx context.Context, model ConnectionResourceModel, diags *diag.Diagnostics) map[string]string {
	fields := map[string]string{}
	for _, held := range []types.Map{model.Credentials, model.SecretCredentials} {
		if held.IsNull() {
			continue
		}
		part := map[string]string{}
		diags.Append(held.ElementsAs(ctx, &part, false)...)
		for field, value := range part {
			fields[field] = value
		}
	}
	return fields
}

// connectionSettings is the settings to send, or nil when the plan has none.
func connectionSettings(ctx context.Context, planned types.Map, diags *diag.Diagnostics) *map[string]string {
	if len(planned.Elements()) == 0 {
		return nil
	}
	settings := map[string]string{}
	diags.Append(planned.ElementsAs(ctx, &settings, false)...)
	return &settings
}

func (r *ConnectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ConnectionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.CreateConnectionRequest{
		Provider:               costnative.ProviderKey(plan.ProviderKey.ValueString()),
		Name:                   knownString(plan.Name),
		Description:            knownString(plan.Description),
		Credentials:            signInFields(ctx, plan, &resp.Diagnostics),
		AuthenticationMethod:   knownAs[costnative.ConnectionAuthenticationMethod](plan.AuthenticationMethod),
		Settings:               connectionSettings(ctx, plan.Settings, &resp.Diagnostics),
		CustomProvider:         customProviderSetup(ctx, plan.CustomProvider, &resp.Diagnostics),
		SyncIntervalMinutes:    knownInt(plan.SyncIntervalMinutes),
		IsAutomaticSyncEnabled: knownBool(plan.IsAutomaticSyncEnabled),
		CollectHourly:          knownBool(plan.CollectHourly),
		RepeatsConnectedBill:   knownBool(plan.RepeatsConnectedBill),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	connection, err := retryingAccessPending(ctx, func() (*costnative.Connection, error) {
		return r.client.CreateConnection(ctx, body)
	}, accessPendingRetryInterval, accessPendingRetryTimeouts)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create connection", err)
		return
	}

	mapConnectionToModel(connection, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, connection.ETag)...)
}

func (r *ConnectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ConnectionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	connection, err := r.client.GetConnection(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read connection", err)
		return
	}

	mapConnectionToModel(connection, &state)
	state.DeletionProtection = orProtected(state.DeletionProtection)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, connection.ETag)...)
}

func (r *ConnectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ConnectionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.UpdateConnectionRequest{
		Name:                   changed(plan.Name, state.Name, knownString(plan.Name)),
		SyncIntervalMinutes:    changed(plan.SyncIntervalMinutes, state.SyncIntervalMinutes, knownInt(plan.SyncIntervalMinutes)),
		IsAutomaticSyncEnabled: changed(plan.IsAutomaticSyncEnabled, state.IsAutomaticSyncEnabled, knownBool(plan.IsAutomaticSyncEnabled)),
		CollectHourly:          changed(plan.CollectHourly, state.CollectHourly, knownBool(plan.CollectHourly)),
		RepeatsConnectedBill:   changed(plan.RepeatsConnectedBill, state.RepeatsConnectedBill, knownBool(plan.RepeatsConnectedBill)),
	}
	if !plan.Description.Equal(state.Description) {
		body.Description = orNull(knownString(plan.Description))
	}
	// The API takes another method only together with the credentials it signs in with.
	if !plan.AuthenticationMethod.Equal(state.AuthenticationMethod) {
		body.AuthenticationMethod = knownAs[costnative.ConnectionAuthenticationMethod](plan.AuthenticationMethod)
	}
	if body.AuthenticationMethod != nil || !plan.Credentials.Equal(state.Credentials) || !plan.SecretCredentials.Equal(state.SecretCredentials) {
		body.Credentials = costnative.Ptr(signInFields(ctx, plan, &resp.Diagnostics))
	}
	if !plan.Settings.Equal(state.Settings) {
		body.Settings = orNull(connectionSettings(ctx, plan.Settings, &resp.Diagnostics))
	}
	if !plan.CustomProvider.Equal(state.CustomProvider) {
		body.CustomProvider = orNull(customProviderSetup(ctx, plan.CustomProvider, &resp.Diagnostics))
	}
	if resp.Diagnostics.HasError() {
		return
	}

	// The update sends only what changed, so a retry over an unchanged connection writes what the
	// first attempt would have.
	id := state.ID.ValueString()
	var connection *costnative.Connection
	var err error
	if reflect.ValueOf(body).IsZero() {
		// Only deletion_protection changed, which the API does not know: nothing to send.
		connection, err = r.client.GetConnection(ctx, id)
	} else {
		err = retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
			var err error
			// New credentials refused as access pending changed nothing, so the same request, under the
			// same condition, is sent again.
			connection, err = retryingAccessPending(ctx, func() (*costnative.Connection, error) {
				return r.client.UpdateConnection(ctx, id, body, condition)
			}, accessPendingRetryInterval, accessPendingRetryTimeouts)
			return err
		}, func() (string, bool, error) {
			return r.readUnchanged(ctx, id, state)
		})
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Connection", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update connection", err)
		return
	}

	mapConnectionToModel(connection, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, connection.ETag)...)
}

func (r *ConnectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ConnectionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.refuseProtectedDelete(state.DeletionProtection, &resp.Diagnostics) {
		return
	}

	id := state.ID.ValueString()
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteConnection(ctx, id, condition)
	}, func() (string, bool, error) {
		return r.readUnchanged(ctx, id, state)
	})
	if costnative.IsNotFound(err) || changedOutsideTerraform(err, &resp.Diagnostics, "Connection", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete connection", err)
	}
}

// readUnchanged reads the connection again for retryWhenUnchanged: its version, and whether it reads
// as before does. What Costnative writes each time it syncs the connection is in no attribute.
func (r *ConnectionResource) readUnchanged(ctx context.Context, id string, before ConnectionResourceModel) (string, bool, error) {
	connection, err := r.client.GetConnection(ctx, id)
	if err != nil {
		return "", false, err
	}
	read := before
	mapConnectionToModel(connection, &read)
	return connection.ETag, sameAttributes(read, before), nil
}

func (r *ConnectionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, connectionIDPrefix)
}

// mapConnectionToModel writes what the API answers. It never answers credentials, so the model keeps its
// own.
func mapConnectionToModel(c *costnative.Connection, model *ConnectionResourceModel) {
	model.ID = types.StringValue(c.ID)
	model.ProviderKey = types.StringValue(string(c.Provider))
	model.Name = sameTrimmed(model.Name, c.Name)
	model.AuthenticationMethod = types.StringValue(string(c.AuthenticationMethod))
	model.CustomProvider = customProviderObject(c.CustomProvider, model.CustomProvider)
	model.AccountID = optionalString(c.AccountID)
	model.SyncIntervalMinutes = types.Int64Value(int64(c.SyncIntervalMinutes))
	model.IsAutomaticSyncEnabled = types.BoolValue(c.IsAutomaticSyncEnabled)
	model.CollectHourly = types.BoolValue(c.CollectHourly)
	model.RepeatsConnectedBill = types.BoolValue(c.RepeatsConnectedBill)
	model.CreatedAt = timeText(c.CreatedAt)

	// No settings read back as an unset attribute, unless the configuration says {} itself.
	if len(c.Settings) > 0 || model.Settings.IsNull() || len(model.Settings.Elements()) > 0 {
		if len(c.Settings) == 0 {
			model.Settings = types.MapNull(types.StringType)
		} else {
			configured := model.Settings.Elements()
			settings := make(map[string]attr.Value, len(c.Settings))
			for name, value := range c.Settings {
				written, set := configured[name].(types.String)
				if !set && filledIn(name, configured) {
					continue
				}
				settings[name] = sameTrimmed(written, value)
			}
			model.Settings = types.MapValueMust(types.StringType, settings)
		}
	}

	// An empty description is none, unless the configuration says "" itself.
	switch {
	case c.Description != nil && *c.Description != "":
		model.Description = types.StringValue(*c.Description)
	case model.Description.IsUnknown() || model.Description.ValueString() != "":
		model.Description = types.StringNull()
	}
}

// filledIn reports a setting the API stored because the configuration names an export bucket without it. An apply
// has to read back the settings it planned, so the state leaves it out. An import has no configuration yet, so it
// reads every setting, which keepExportNames then plans.
func filledIn(name string, configured map[string]attr.Value) bool {
	_, bucket := configured["export_bucket"]
	return bucket && (name == "export_prefix" || name == "export_name")
}

// Access granted seconds earlier in the same apply takes time to propagate, so connecting or rotating
// credentials retries the failures that say so, and only those, for as long as each cloud needs:
// Azure documents up to ten minutes for a role assignment.
var (
	accessPendingRetryInterval = 15 * time.Second
	accessPendingRetryTimeouts = map[string]time.Duration{
		costnative.CodeGCPAccessPending:   3 * time.Minute,
		costnative.CodeAWSAccessPending:   3 * time.Minute,
		costnative.CodeAzureAccessPending: 10 * time.Minute,
	}
)

func retryingAccessPending[T any](
	ctx context.Context,
	call func() (T, error),
	interval time.Duration,
	timeouts map[string]time.Duration,
) (T, error) {
	start := time.Now()
	for {
		result, err := call()
		if err == nil || time.Since(start)+interval >= accessPendingTimeout(err, timeouts) {
			return result, err
		}

		select {
		case <-ctx.Done():
			var none T
			return none, err
		case <-time.After(interval):
		}
	}
}

// accessPendingTimeout is how long to retry err for, zero for a failure that waiting does not change.
func accessPendingTimeout(err error, timeouts map[string]time.Duration) time.Duration {
	for code, timeout := range timeouts {
		if costnative.HasCode(err, code) {
			return timeout
		}
	}
	return 0
}
