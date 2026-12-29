// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

// Package provider translates between Terraform values and internal/naming.
package provider

import (
	"context"
	_ "embed"
	"fmt"

	"terraform-provider-resourcenamingtool/internal/naming"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

//go:embed descriptions/provider_markdown_description.md
var providerDescription string

var _ provider.ProviderWithFunctions = &resourceNamingProvider{}

type resourceNamingProvider struct {
	version string
}

// New returns the provider.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &resourceNamingProvider{version: version}
	}
}

type providerModel struct {
	ResourceType types.String `tfsdk:"resource_type"`
	Components   types.Map    `tfsdk:"components"`
	Patterns     types.Map    `tfsdk:"patterns"`
}

func (p *resourceNamingProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "resourcenamingtool"
	resp.Version = p.version
}

func (p *resourceNamingProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: providerDescription,
		Attributes: map[string]schema.Attribute{
			resourceTypeKey: schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Default resource type. It selects the naming pattern.",
			},
			"components": schema.MapNestedAttribute{
				Optional:            true,
				MarkdownDescription: "Default components by name. A pattern uses them as `{name}`, `{name:short}` or `{name:char}`.",
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"fullname":  schema.StringAttribute{Required: true, MarkdownDescription: "Full value."},
					"shortcode": schema.StringAttribute{Optional: true, MarkdownDescription: "Value for `{name:short}`."},
					"char":      schema.StringAttribute{Optional: true, MarkdownDescription: "Value for `{name:char}`."},
				}},
			},
			patternsKey: schema.MapAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Naming patterns by resource type. An entry wins over the built-in pattern.",
			},
		},
	}
}

func (p *resourceNamingProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var model providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The data source cannot return unknown values, so say which setting is late.
	for name, value := range map[string]attr.Value{resourceTypeKey: model.ResourceType, "components": model.Components, patternsKey: model.Patterns} {
		raw, err := value.ToTerraformValue(ctx)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root(name), "Invalid provider setting", err.Error())
		} else if !raw.IsFullyKnown() {
			resp.Diagnostics.AddAttributeError(path.Root(name), "Provider setting is not known yet",
				fmt.Sprintf("%q is not known at plan time. Pass late values as a function override instead.", name))
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	layer, err := settingsLayer(model)
	if err != nil {
		resp.Diagnostics.AddError("Invalid provider settings", err.Error())
		return
	}
	resp.DataSourceData = layer
}

// settingsLayer converts the provider block to a layer.
func settingsLayer(model providerModel) (naming.Layer, error) {
	layer := naming.Layer{Patterns: map[string]string{}, Components: map[string]naming.Component{}}
	if !model.ResourceType.IsNull() {
		layer.ResourceType = model.ResourceType.ValueStringPointer()
	}
	if !model.Patterns.IsNull() {
		if err := readPatterns(model.Patterns, layer.Patterns); err != nil {
			return layer, err
		}
	}
	for name, value := range model.Components.Elements() {
		if name == resourceTypeKey || name == patternsKey || name == "components" {
			return layer, fmt.Errorf("component name %q is reserved", name)
		}
		if value.IsNull() {
			continue
		}
		component, err := componentFromValue(name, value)
		if err != nil {
			return layer, err
		}
		layer.Components[name] = component
	}
	return layer, nil
}

func (p *resourceNamingProvider) Resources(context.Context) []func() resource.Resource { return nil }

func (p *resourceNamingProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{NewContextDataSource}
}

func (p *resourceNamingProvider) Functions(context.Context) []func() function.Function {
	return []func() function.Function{NewNameFunction}
}
