package apidiag

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// providerName begins the name of every type.
const providerName = "costnative"

type configuredResource interface {
	resource.ResourceWithConfigure
	resource.ResourceWithModifyPlan
}

// Resource binds AddError to the arguments of r, for every call r makes. A resource that checks nothing at
// plan, as none of this provider's may, is returned as it is and keeps the API's words. An optional interface
// of the framework this does not pass on would be lost, so TestBindingKeepsWhatAResourceCanDo names them all.
func Resource(r resource.Resource) resource.Resource {
	inner, ok := r.(configuredResource)
	if !ok {
		return r
	}
	bound := boundResource{inner}
	if importer, ok := r.(resource.ResourceWithImportState); ok {
		return importableResource{bound, importer}
	}
	return bound
}

type boundResource struct{ configuredResource }

var (
	_ resource.ResourceWithValidateConfig   = boundResource{}
	_ resource.ResourceWithConfigValidators = boundResource{}
)

func (b boundResource) place(ctx context.Context, diags *diag.Diagnostics, config tftypes.Value) {
	if !hasRefusal(*diags) {
		return
	}
	var named resource.MetadataResponse
	b.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: providerName}, &named)
	var described resource.SchemaResponse
	b.Schema(ctx, resource.SchemaRequest{}, &described)
	*diags = place(*diags, arguments{
		typ: described.Schema.Type(), writable: writable(ctx, described.Schema.AttributeAtPath),
		renames: renames[named.TypeName], config: config,
	}.find)
}

func (b boundResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	b.configuredResource.Create(ctx, req, resp)
	b.place(ctx, &resp.Diagnostics, req.Config.Raw)
}

func (b boundResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	b.configuredResource.Read(ctx, req, resp)
	b.place(ctx, &resp.Diagnostics, tftypes.Value{})
}

func (b boundResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	b.configuredResource.Update(ctx, req, resp)
	b.place(ctx, &resp.Diagnostics, req.Config.Raw)
}

func (b boundResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	b.configuredResource.Delete(ctx, req, resp)
	b.place(ctx, &resp.Diagnostics, tftypes.Value{})
}

func (b boundResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	b.configuredResource.ModifyPlan(ctx, req, resp)
	b.place(ctx, &resp.Diagnostics, req.Config.Raw)
}

func (b boundResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if inner, ok := b.configuredResource.(resource.ResourceWithValidateConfig); ok {
		inner.ValidateConfig(ctx, req, resp)
	}
}

func (b boundResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	if inner, ok := b.configuredResource.(resource.ResourceWithConfigValidators); ok {
		return inner.ConfigValidators(ctx)
	}
	return nil
}

// importableResource is apart because the framework tells a customer that a resource without the method
// cannot be imported.
type importableResource struct {
	boundResource
	importer resource.ResourceWithImportState
}

func (b importableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	b.importer.ImportState(ctx, req, resp)
	b.place(ctx, &resp.Diagnostics, tftypes.Value{})
}

// DataSource binds AddError to the arguments of d, as Resource does.
func DataSource(d datasource.DataSource) datasource.DataSource {
	inner, ok := d.(datasource.DataSourceWithConfigure)
	if !ok {
		return d
	}
	return boundDataSource{inner}
}

type boundDataSource struct {
	datasource.DataSourceWithConfigure
}

var (
	_ datasource.DataSourceWithValidateConfig   = boundDataSource{}
	_ datasource.DataSourceWithConfigValidators = boundDataSource{}
)

func (b boundDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	b.DataSourceWithConfigure.Read(ctx, req, resp)
	if !hasRefusal(resp.Diagnostics) {
		return
	}
	var described datasource.SchemaResponse
	b.Schema(ctx, datasource.SchemaRequest{}, &described)
	resp.Diagnostics = place(resp.Diagnostics, arguments{
		typ: described.Schema.Type(), writable: writable(ctx, described.Schema.AttributeAtPath), config: req.Config.Raw,
	}.find)
}

func (b boundDataSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	if inner, ok := b.DataSourceWithConfigure.(datasource.DataSourceWithValidateConfig); ok {
		inner.ValidateConfig(ctx, req, resp)
	}
}

func (b boundDataSource) ConfigValidators(ctx context.Context) []datasource.ConfigValidator {
	if inner, ok := b.DataSourceWithConfigure.(datasource.DataSourceWithConfigValidators); ok {
		return inner.ConfigValidators(ctx)
	}
	return nil
}
