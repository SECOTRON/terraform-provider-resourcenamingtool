// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package provider

import (
	"context"
	_ "embed"

	"terraform-provider-resourcenamingtool/internal/naming"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

//go:embed descriptions/generate_resource_name_markdown_description.md
var nameDescription string

var _ function.Function = nameFunction{}

type nameFunction struct{}

// NewNameFunction returns the generate_resource_name function. It depends only
// on its arguments, because Terraform calls functions without provider
// configuration.
func NewNameFunction() function.Function { return nameFunction{} }

func (nameFunction) Metadata(_ context.Context, _ function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "generate_resource_name"
}

// Null arguments stay disallowed: with AllowNullValue, OpenTofu returns a null
// name instead of calling the function.
func (nameFunction) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:             "Generate a resource name",
		MarkdownDescription: nameDescription,
		Parameters: []function.Parameter{function.DynamicParameter{
			Name:                "context",
			MarkdownDescription: "A layer, usually `data.resourcenamingtool_context.<name>.value`.",
		}},
		VariadicParameter: function.DynamicParameter{
			Name:                "overrides",
			MarkdownDescription: "Layers that replace keys of the context.",
		},
		Return: function.StringReturn{},
	}
}

func (nameFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var base types.Dynamic
	var overrides types.Tuple
	if resp.Error = req.Arguments.Get(ctx, &base, &overrides); resp.Error != nil {
		return
	}

	first, err := layerFromValue(base)
	if err != nil {
		resp.Error = function.NewArgumentFuncError(0, err.Error())
		return
	}
	layers := []naming.Layer{first}
	for i, override := range overrides.Elements() {
		layer, err := layerFromValue(override)
		if err != nil {
			resp.Error = function.NewArgumentFuncError(int64(i+1), err.Error())
			return
		}
		layers = append(layers, layer)
	}

	name, err := naming.Render(naming.Merge(layers...), naming.Builtins())
	if err != nil {
		resp.Error = function.NewFuncError(err.Error())
		return
	}
	resp.Error = resp.Result.Set(ctx, name)
}
