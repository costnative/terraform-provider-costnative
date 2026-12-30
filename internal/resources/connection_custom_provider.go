package resources

import (
	"context"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

type customProviderModel struct {
	UploadFormat          types.String `tfsdk:"upload_format"`
	HetznerCustomerNumber types.String `tfsdk:"hetzner_customer_number"`
	ColumnMapping         types.Object `tfsdk:"column_mapping"`
}

type columnMappingModel struct {
	Columns              types.Map    `tfsdk:"columns"`
	Values               types.Map    `tfsdk:"values"`
	Tags                 types.Set    `tfsdk:"tags"`
	Delimiter            types.String `tfsdk:"delimiter"`
	DecimalSeparator     types.String `tfsdk:"decimal_separator"`
	DateFormat           types.String `tfsdk:"date_format"`
	IsPeriodEndInclusive types.Bool   `tfsdk:"is_period_end_inclusive"`
	Encoding             types.String `tfsdk:"encoding"`
}

var columnMappingAttrTypes = map[string]attr.Type{
	"columns":                 types.MapType{ElemType: types.StringType},
	"values":                  types.MapType{ElemType: types.StringType},
	"tags":                    types.SetType{ElemType: types.StringType},
	"delimiter":               types.StringType,
	"decimal_separator":       types.StringType,
	"date_format":             types.StringType,
	"is_period_end_inclusive": types.BoolType,
	"encoding":                types.StringType,
}

var customProviderAttrTypes = map[string]attr.Type{
	"upload_format":           types.StringType,
	"hetzner_customer_number": types.StringType,
	"column_mapping":          types.ObjectType{AttrTypes: columnMappingAttrTypes},
}

func customProviderAttribute() schema.SingleNestedAttribute {
	withDefault := func(value, description string, allowed ...string) schema.StringAttribute {
		return schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Default:     stringdefault.StaticString(value),
			Description: description,
			Validators:  []validator.String{stringvalidator.OneOf(allowed...)},
		}
	}

	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "What the files uploaded to a custom provider (provider_key custom) hold and how they are read. Left out, " +
			"they are FOCUS CSV files. Only a custom provider takes it.",
		Attributes: map[string]schema.Attribute{
			"upload_format": schema.StringAttribute{
				Required: true,
				Description: "What an upload holds: focusCsv, mappedCsv for a CSV in another layout, eInvoice or " +
					"hetznerStatement. It cannot change while the connection has uploads.",
				Validators: []validator.String{oneOf(costnative.CustomCostUploadFormatFocusCSV, costnative.CustomCostUploadFormatMappedCSV,
					costnative.CustomCostUploadFormatEInvoice, costnative.CustomCostUploadFormatHetznerStatement)},
			},
			"hetzner_customer_number": schema.StringAttribute{
				Optional: true,
				Description: "The Customer ID on your Hetzner invoices, a K and ten digits. Required for hetznerStatement and " +
					"refused for any other format.",
			},
			"column_mapping": schema.SingleNestedAttribute{
				Optional: true,
				Description: "Which columns of the CSV fill which cost fields. Only for mappedCsv, which takes no upload " +
					"without one. A change applies from the next upload on.",
				Attributes: map[string]schema.Attribute{
					"columns": schema.MapAttribute{
						Required:    true,
						ElementType: types.StringType,
						Description: "The header of the column each FOCUS cost field is read from, by the field's name. " +
							"ChargePeriodStart and BilledCost are required here, and BillingCurrency, ServiceName and " +
							"ChargeCategory either here or in values.",
						Validators: []validator.Map{mapvalidator.ValueStringsAre(trimmedValidator{})},
					},
					"values": schema.MapAttribute{
						Optional:    true,
						ElementType: types.StringType,
						Description: "The value a FOCUS cost field has on every row, by the field's name.",
						Validators:  []validator.Map{mapvalidator.SizeAtLeast(1), mapvalidator.ValueStringsAre(trimmedValidator{})},
					},
					"tags": schema.SetAttribute{
						Optional:    true,
						ElementType: types.StringType,
						Description: "The headers of the columns to keep as tags, each header the tag's key.",
						Validators:  []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(trimmedValidator{})},
					},
					"delimiter":         withDefault(",", "What separates the columns: a comma, a semicolon, a tab or a vertical bar. Defaults to a comma.", ",", ";", "\t", "|"),
					"decimal_separator": withDefault(".", "What separates the decimals of a number: a point or a comma. Defaults to a point.", ".", ","),
					"date_format": withDefault(string(costnative.CSVDateFormatYearMonthDayDashes), "How dates are written: yyyy-MM-dd, dd.MM.yyyy, dd/MM/yyyy, MM/dd/yyyy, "+
						"yyyy/MM/dd, yyyyMMdd or iso8601. Defaults to yyyy-MM-dd.",
						enumTexts([]costnative.CSVDateFormat{
							costnative.CSVDateFormatYearMonthDayDashes, costnative.CSVDateFormatDayMonthYearDots,
							costnative.CSVDateFormatDayMonthYearSlashes, costnative.CSVDateFormatMonthDayYearSlashes,
							costnative.CSVDateFormatYearMonthDaySlashes, costnative.CSVDateFormatYearMonthDay,
							costnative.CSVDateFormatIso8601,
						})...),
					"is_period_end_inclusive": schema.BoolAttribute{
						Optional: true,
						Computed: true,
						Default:  booldefault.StaticBool(false),
						Description: "Whether the column of ChargePeriodEnd names the last day a charge covers instead of the " +
							"day after it. Defaults to false.",
					},
					"encoding": withDefault(string(costnative.CSVEncodingUtf8), "The text encoding of the file: utf-8 or windows-1252. Defaults to utf-8.",
						enumTexts([]costnative.CSVEncoding{costnative.CSVEncodingUtf8, costnative.CSVEncodingWindows1252})...),
				},
			},
		},
	}
}

// trimmedValidator refuses a text the API would trim, which would read back as a change on every plan.
type trimmedValidator struct{}

func (trimmedValidator) Description(context.Context) string {
	return "must not be blank, or start or end with a space"
}

func (v trimmedValidator) MarkdownDescription(ctx context.Context) string { return v.Description(ctx) }

func (v trimmedValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if value := req.ConfigValue.ValueString(); value == "" || value != strings.TrimSpace(value) {
		resp.Diagnostics.AddAttributeError(req.Path, "Text with spaces around it", "The value "+v.Description(ctx)+".")
	}
}

// customProviderSetup is the setup to send, or nil when the plan has none.
func customProviderSetup(ctx context.Context, planned types.Object, diags *diag.Diagnostics) *costnative.CustomProviderSetupRequest {
	if planned.IsNull() || planned.IsUnknown() {
		return nil
	}
	var model customProviderModel
	diags.Append(planned.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	setup := &costnative.CustomProviderSetupRequest{
		UploadFormat:          costnative.CustomCostUploadFormat(model.UploadFormat.ValueString()),
		HetznerCustomerNumber: knownString(model.HetznerCustomerNumber),
	}
	if model.ColumnMapping.IsNull() {
		return setup
	}

	var mapping columnMappingModel
	diags.Append(model.ColumnMapping.As(ctx, &mapping, basetypes.ObjectAsOptions{})...)
	sent := &costnative.CSVColumnMappingRequest{
		Columns:              map[string]string{},
		Delimiter:            knownString(mapping.Delimiter),
		DecimalSeparator:     knownString(mapping.DecimalSeparator),
		DateFormat:           knownAs[costnative.CSVDateFormat](mapping.DateFormat),
		IsPeriodEndInclusive: knownBool(mapping.IsPeriodEndInclusive),
		Encoding:             knownAs[costnative.CSVEncoding](mapping.Encoding),
	}
	diags.Append(mapping.Columns.ElementsAs(ctx, &sent.Columns, false)...)
	if !mapping.Values.IsNull() {
		diags.Append(mapping.Values.ElementsAs(ctx, &sent.Values, false)...)
	}
	if !mapping.Tags.IsNull() {
		diags.Append(mapping.Tags.ElementsAs(ctx, &sent.Tags, false)...)
	}
	setup.ColumnMapping = sent
	return setup
}

// customProviderObject is the setup the API answers. It answers one for every custom provider, so the default one reads
// as unset where the configuration names none.
func customProviderObject(setup *costnative.CustomProviderSetup, configured types.Object) types.Object {
	if setup == nil || configured.IsNull() && setup.UploadFormat == costnative.CustomCostUploadFormatFocusCSV {
		return types.ObjectNull(customProviderAttrTypes)
	}
	mapping := types.ObjectNull(columnMappingAttrTypes)
	if m := setup.ColumnMapping; m != nil {
		mapping = types.ObjectValueMust(columnMappingAttrTypes, map[string]attr.Value{
			"columns":                 textMap(m.Columns),
			"values":                  textMap(m.Values),
			"tags":                    textSet(m.Tags),
			"delimiter":               types.StringValue(m.Delimiter),
			"decimal_separator":       types.StringValue(m.DecimalSeparator),
			"date_format":             types.StringValue(string(m.DateFormat)),
			"is_period_end_inclusive": types.BoolValue(m.IsPeriodEndInclusive),
			"encoding":                types.StringValue(string(m.Encoding)),
		})
	}
	return types.ObjectValueMust(customProviderAttrTypes, map[string]attr.Value{
		"upload_format":           types.StringValue(string(setup.UploadFormat)),
		"hetzner_customer_number": types.StringPointerValue(setup.HetznerCustomerNumber),
		"column_mapping":          mapping,
	})
}

func textMap(texts map[string]string) types.Map {
	if len(texts) == 0 {
		return types.MapNull(types.StringType)
	}
	values := make(map[string]attr.Value, len(texts))
	for name, text := range texts {
		values[name] = types.StringValue(text)
	}
	return types.MapValueMust(types.StringType, values)
}

func textSet(texts []string) types.Set {
	if len(texts) == 0 {
		return types.SetNull(types.StringType)
	}
	values := make([]attr.Value, len(texts))
	for i, text := range texts {
		values[i] = types.StringValue(text)
	}
	return types.SetValueMust(types.StringType, values)
}
