package resources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &ProviderTrustIdentityResource{}
	_ resource.ResourceWithConfigure      = &ProviderTrustIdentityResource{}
	_ resource.ResourceWithModifyPlan     = &ProviderTrustIdentityResource{}
	_ resource.ResourceWithValidateConfig = &ProviderTrustIdentityResource{}
)

// ProviderTrustIdentityResource is what an account at one provider trusts, or shares its data with, so that its
// connection stores no secret. It belongs to the organization, not to this configuration: creating it provisions it,
// a refresh reads it, and destroying it only forgets it.
type ProviderTrustIdentityResource struct {
	managed
}

type ProviderTrustIdentityResourceModel struct {
	ID                   types.String `tfsdk:"id"`
	ProviderKey          types.String `tfsdk:"provider_key"`
	Issuer               types.String `tfsdk:"issuer"`
	Subject              types.String `tfsdk:"subject"`
	Audience             types.String `tfsdk:"audience"`
	ServiceAccountEmail  types.String `tfsdk:"service_account_email"`
	GoogleOrganizationID types.String `tfsdk:"google_organization_id"`
	DirectoryCustomerID  types.String `tfsdk:"directory_customer_id"`
}

func NewProviderTrustIdentityResource() resource.Resource {
	return &ProviderTrustIdentityResource{managed{name: "provider_trust_identity", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageConnections},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityManageConnections},
	}}}
}

func (r *ProviderTrustIdentityResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	computed := func(description string) schema.StringAttribute {
		return schema.StringAttribute{
			Computed:      true,
			Description:   description,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		}
	}

	resp.Schema = schema.Schema{
		Description: "The identity Costnative signs in to your account at one provider with, so that no secret reaches " +
			"Terraform state. For Azure and every other provider that takes a federated credential, add the trust there with " +
			"`issuer`, `subject` and `audience`, then connect it with `authentication_method = \"federated\"`. For Google " +
			"Cloud, grant `service_account_email` BigQuery Data Viewer on your billing export's dataset, then connect the " +
			"billing account. For AWS, read the data source of the same name, because there is nothing to create. " +
			"The identity is created on first use and belongs to the organization: destroying this resource only removes it " +
			"from state. Costnative deletes a service account that no connection or Cloud Storage destination has used for a " +
			"while. The next plan then creates it again, with the grants that depend on it. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id": computed("The provider's key. An organization has one identity for each provider."),
			"provider_key": schema.StringAttribute{
				Required: true,
				Description: "The provider the identity signs in to, by the `provider_key` its `costnative_connection` takes, " +
					"such as `azure` or `gcp`. `aws` is refused, and so is a provider that has no such identity.",
				Validators:    []validator.String{oneOf(validators.ProviderKeys()...)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"issuer":   computed("The issuer your account trusts. Null for a provider that takes no federated credential."),
			"subject":  computed("The subject the trust names, unique to your organization. Null for a provider that takes no federated credential."),
			"audience": computed("The audience the trust names, one for each provider. Null for a provider that takes no federated credential."),
			"service_account_email": computed("The email address of the service account to share your Google Cloud billing " +
				"export, BigQuery dataset or spreadsheet with. Set too for a provider that matches the federated token on an " +
				"address beside its subject. Null for every other provider."),
			"google_organization_id": computed("Costnative's Google Cloud organization ID, for a domain-restricted sharing " +
				"policy to allow. Null when it is not known, and for a provider outside Google."),
			"directory_customer_id": computed("Costnative's Google Workspace customer ID, for a domain-restricted " +
				"sharing policy to allow. Null when it is not known, and for a provider outside Google."),
		},
	}
}

// ValidateConfig refuses AWS, whose values a plan must know: a resource shows them only after apply.
func (r *ProviderTrustIdentityResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var key types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("provider_key"), &key)...)
	if key.ValueString() == string(costnative.ProviderKeyAWS) {
		resp.Diagnostics.AddAttributeError(path.Root("provider_key"), "Nothing to create for AWS",
			"Your AWS role trusts a role of Costnative that is already there. Read it and your external ID with "+
				"data \"costnative_provider_trust_identity\", which a plan knows before anything is applied.")
	}
}

func (r *ProviderTrustIdentityResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ProviderTrustIdentityResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	identity, err := r.client.ProvisionProviderTrustIdentity(ctx, plan.ProviderKey.ValueString())
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create the trust identity", err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, providerTrustIdentityModel(plan.ProviderKey, identity))...)
}

// Read follows the identity: Costnative may recreate it, which gives it a new subject, and the provider's trust must
// follow it or the connection's sign-in is refused. One that is gone leaves the state, because only a create in the
// plan makes Terraform apply the grants on it again.
func (r *ProviderTrustIdentityResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var current ProviderTrustIdentityResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &current)...)
	if resp.Diagnostics.HasError() {
		return
	}
	identity, err := r.client.GetProviderTrustIdentity(ctx, current.ProviderKey.ValueString())
	if costnative.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read the trust identity", err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, providerTrustIdentityModel(current.ProviderKey, identity))...)
}

func providerTrustIdentityModel(key types.String, identity *costnative.ProviderTrustIdentity) ProviderTrustIdentityResourceModel {
	return ProviderTrustIdentityResourceModel{
		ID:                   key,
		ProviderKey:          key,
		Issuer:               types.StringPointerValue(identity.Issuer),
		Subject:              types.StringPointerValue(identity.Subject),
		Audience:             types.StringPointerValue(identity.Audience),
		ServiceAccountEmail:  types.StringPointerValue(identity.ServiceAccountEmail),
		GoogleOrganizationID: types.StringPointerValue(identity.GoogleOrganizationID),
		DirectoryCustomerID:  types.StringPointerValue(identity.DirectoryCustomerID),
	}
}

// Update has nothing to change: the one argument replaces the resource.
func (r *ProviderTrustIdentityResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var state ProviderTrustIdentityResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *ProviderTrustIdentityResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning(
		"Trust identity kept",
		"The identity belongs to your Costnative organization and is not deleted. Remove the trust or the grants you "+
			"gave it at the provider to revoke Costnative's access.",
	)
}
