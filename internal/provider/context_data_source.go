// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package provider

import (
	"context"
	"fmt"

	"terraform-provider-resourcenamingtool/internal/naming"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = &contextDataSource{}

type contextDataSource struct {
	layer naming.Layer
}

// NewContextDataSource returns the resourcenamingtool_context data source.
func NewContextDataSource() datasource.DataSource { return &contextDataSource{} }

func (d *contextDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_context"
}

func (d *contextDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The settings of the provider block, to pass as the first argument of `generate_resource_name`.",
		Attributes: map[string]schema.Attribute{
			"value": schema.DynamicAttribute{
				Computed:            true,
				MarkdownDescription: "The provider settings as a layer. Unset keys are left out.",
			},
		},
	}
}

func (d *contextDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	layer, ok := req.ProviderData.(naming.Layer)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	d.layer = layer
}

func (d *contextDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	value, err := layerToValue(ctx, d.layer)
	if err != nil {
		resp.Diagnostics.AddError("Cannot build the context", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &struct {
		Value types.Dynamic `tfsdk:"value"`
	}{types.DynamicValue(value)})...)
}

// layerToValue is the reverse of layerFromValue. Unset keys are left out.
func layerToValue(ctx context.Context, layer naming.Layer) (types.Object, error) {
	values := map[string]attr.Value{}
	if layer.ResourceType != nil {
		values[resourceTypeKey] = types.StringValue(*layer.ResourceType)
	}
	if len(layer.Patterns) > 0 {
		patterns := map[string]attr.Value{}
		for resourceType, pattern := range layer.Patterns {
			patterns[resourceType] = types.StringValue(pattern)
		}
		value, diags := types.MapValue(types.StringType, patterns)
		if diags.HasError() {
			return types.Object{}, fmt.Errorf("patterns: %v", diags)
		}
		values[patternsKey] = value
	}
	for name, component := range layer.Components {
		fields := map[string]attr.Value{"fullname": types.StringValue(component.Full)}
		if component.Short != "" {
			fields["shortcode"] = types.StringValue(component.Short)
		}
		if component.Char != "" {
			fields["char"] = types.StringValue(component.Char)
		}
		value, err := object(ctx, fields)
		if err != nil {
			return types.Object{}, fmt.Errorf("component %q: %w", name, err)
		}
		values[name] = value
	}
	return object(ctx, values)
}

func object(ctx context.Context, values map[string]attr.Value) (types.Object, error) {
	attrTypes := map[string]attr.Type{}
	for key, value := range values {
		attrTypes[key] = value.Type(ctx)
	}
	result, diags := types.ObjectValue(attrTypes, values)
	if diags.HasError() {
		return result, fmt.Errorf("%v", diags)
	}
	return result, nil
}
