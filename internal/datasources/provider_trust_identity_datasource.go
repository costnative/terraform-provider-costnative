package datasources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &ProviderTrustIdentityDataSource{}
	_ datasource.DataSourceWithConfigure = &ProviderTrustIdentityDataSource{}
)

// codeNotProvisioned is the API's code for an identity that a create at the same address makes.
const codeNotProvisioned = "not_provisioned"

// ProviderTrustIdentityDataSource reads whom an account at one provider trusts, or shares its data with. For AWS that
// is Costnative's role and the organization's external ID, which stay the same, so the cost-access module can build its
// trust policy from them on every plan.
type ProviderTrustIdentityDataSource struct {
	reader
}

type ProviderTrustIdentityDataSourceModel struct {
	ProviderKey          types.String `tfsdk:"provider_key"`
	PrincipalArn         types.String `tfsdk:"principal_arn"`
	ExternalID           types.String `tfsdk:"external_id"`
	TemplateURL          types.String `tfsdk:"template_url"`
	Region               types.String `tfsdk:"region"`
	Issuer               types.String `tfsdk:"issuer"`
	Subject              types.String `tfsdk:"subject"`
	Audience             types.String `tfsdk:"audience"`
	ServiceAccountEmail  types.String `tfsdk:"service_account_email"`
	GoogleOrganizationID types.String `tfsdk:"google_organization_id"`
	DirectoryCustomerID  types.String `tfsdk:"directory_customer_id"`
}

func NewProviderTrustIdentityDataSource() datasource.DataSource {
	return &ProviderTrustIdentityDataSource{}
}

func (d *ProviderTrustIdentityDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_provider_trust_identity"
}

func (d *ProviderTrustIdentityDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	computed := func(description string) schema.StringAttribute {
		return schema.StringAttribute{Computed: true, Description: description}
	}
	resp.Schema = schema.Schema{
		Description: "Reads whom your account at one provider trusts, or shares its data with, before it is connected. " +
			"For AWS, the role and the external ID that the costnative/cost-access/aws module takes. Every other " +
			"provider's identity is created once, by the resource of the same name.",
		Attributes: map[string]schema.Attribute{
			"provider_key": schema.StringAttribute{
				Required:    true,
				Description: "The provider, by the `provider_key` its `costnative_connection` takes, such as `aws`.",
				Validators:  []validator.String{oneOf(validators.ProviderKeys()...)},
			},
			"principal_arn": computed("The ARN of the Costnative role that your IAM role trusts. Null for every provider but AWS."),
			"external_id": computed("The external ID your IAM role's trust policy requires. Each organization has its own, " +
				"and it is no secret. Null for every provider but AWS."),
			"template_url": computed("The address of the CloudFormation template that creates the role and the cost export. " +
				"Null when there is none to offer, and for every provider but AWS."),
			"region": computed("The AWS region the template runs in and creates the cost export in. Null for every provider but AWS."),
			"issuer": computed("The issuer your account trusts. Null for a provider that takes no federated credential."),
			"subject": computed("The subject the trust names, unique to your organization. Null for a provider that takes no " +
				"federated credential."),
			"audience": computed("The audience the trust names, one for each provider. Null for a provider that takes no federated credential."),
			"service_account_email": computed("The email address of the service account to share your data with. Null for a " +
				"provider that takes none."),
			"google_organization_id": computed("Costnative's Google Cloud organization ID, for a domain-restricted sharing " +
				"policy to allow. Null when it is not known, and for a provider outside Google."),
			"directory_customer_id": computed("Costnative's Google Workspace customer ID, for a domain-restricted sharing " +
				"policy to allow. Null when it is not known, and for a provider outside Google."),
		},
	}
}

func (d *ProviderTrustIdentityDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var key types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("provider_key"), &key)...)
	if resp.Diagnostics.HasError() {
		return
	}
	identity, err := d.client.GetProviderTrustIdentity(ctx, key.ValueString())
	if costnative.HasCode(err, codeNotProvisioned) {
		resp.Diagnostics.AddAttributeError(path.Root("provider_key"), "Not created yet",
			"Your organization has no identity for "+key.ValueString()+" yet. The resource costnative_provider_trust_identity "+
				"creates it and has the same values.")
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read the trust identity", err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &ProviderTrustIdentityDataSourceModel{
		ProviderKey:          key,
		PrincipalArn:         types.StringPointerValue(identity.PrincipalARN),
		ExternalID:           types.StringPointerValue(identity.ExternalID),
		TemplateURL:          types.StringPointerValue(identity.TemplateURL),
		Region:               types.StringPointerValue(identity.Region),
		Issuer:               types.StringPointerValue(identity.Issuer),
		Subject:              types.StringPointerValue(identity.Subject),
		Audience:             types.StringPointerValue(identity.Audience),
		ServiceAccountEmail:  types.StringPointerValue(identity.ServiceAccountEmail),
		GoogleOrganizationID: types.StringPointerValue(identity.GoogleOrganizationID),
		DirectoryCustomerID:  types.StringPointerValue(identity.DirectoryCustomerID),
	})...)
}
