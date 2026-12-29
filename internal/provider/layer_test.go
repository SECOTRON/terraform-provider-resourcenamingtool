// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package provider

import (
	"context"
	"math/big"
	"reflect"
	"strings"
	"testing"

	"terraform-provider-resourcenamingtool/internal/naming"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func obj(values map[string]attr.Value) types.Object {
	attrTypes := map[string]attr.Type{}
	for k, v := range values {
		attrTypes[k] = v.Type(context.Background())
	}
	return types.ObjectValueMust(attrTypes, values)
}

func strMap(values map[string]string) types.Map {
	elements := map[string]attr.Value{}
	for k, v := range values {
		elements[k] = types.StringValue(v)
	}
	return types.MapValueMust(types.StringType, elements)
}

func s(v string) types.String { return types.StringValue(v) }

func TestLayerFromValue(t *testing.T) {
	rt := "x"
	want := naming.Layer{
		ResourceType: &rt,
		Patterns:     map[string]string{"x": "{environment}"},
		Components: map[string]naming.Component{
			"basename":    {Full: "payroll"},
			"environment": {Full: "production", Short: "prd", Char: "p"},
			"region":      {Full: "westeurope", Short: "we"},
		},
	}
	inputs := map[string]attr.Value{
		"objects": obj(map[string]attr.Value{
			"resource_type": s("x"),
			"patterns":      obj(map[string]attr.Value{"x": s("{environment}"), "y": types.StringNull()}),
			"basename":      s("payroll"),
			"environment":   obj(map[string]attr.Value{"fullname": s("production"), "shortcode": s("prd"), "char": s("p")}),
			"region":        strMap(map[string]string{"fullname": "westeurope", "shortcode": "we"}),
			"instance":      types.StringNull(),
		}),
		"nested dynamic and map": types.DynamicValue(obj(map[string]attr.Value{
			"resource_type": types.DynamicValue(s("x")),
			"patterns":      strMap(map[string]string{"x": "{environment}"}),
			"basename":      types.DynamicValue(s("payroll")),
			"environment":   types.DynamicValue(obj(map[string]attr.Value{"fullname": s("production"), "shortcode": s("prd"), "char": types.DynamicValue(s("p"))})),
			"region":        obj(map[string]attr.Value{"fullname": s("westeurope"), "shortcode": s("we"), "char": types.StringNull()}),
		})),
	}
	for name, input := range inputs {
		got, err := layerFromValue(input)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
	}

	got, err := layerFromValue(strMap(map[string]string{"environment": "dev"}))
	if err != nil || got.Components["environment"].Full != "dev" {
		t.Errorf("map layer: %+v, %v", got, err)
	}
	for name, input := range map[string]attr.Value{"null": types.DynamicNull(), "null object": types.ObjectNull(nil)} {
		got, err := layerFromValue(input)
		if err != nil || got.ResourceType != nil || len(got.Components) != 0 || len(got.Patterns) != 0 {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

func TestLayerFromValueErrors(t *testing.T) {
	tests := map[string]struct {
		input attr.Value
		want  []string
	}{
		"string layer":       {s("dev"), []string{"object"}},
		"number component":   {obj(map[string]attr.Value{"instance": types.NumberValue(big.NewFloat(1))}), []string{`"instance"`, "quote it"}},
		"bool component":     {obj(map[string]attr.Value{"instance": types.BoolValue(true)}), []string{`"instance"`, "quote it"}},
		"number field":       {obj(map[string]attr.Value{"instance": obj(map[string]attr.Value{"fullname": types.NumberValue(big.NewFloat(1))})}), []string{`"instance"`, "quote it"}},
		"without fullname":   {obj(map[string]attr.Value{"region": obj(map[string]attr.Value{"shortcode": s("we")})}), []string{`"region"`, "fullname"}},
		"unknown key":        {obj(map[string]attr.Value{"region": obj(map[string]attr.Value{"fullname": s("a"), "short": s("we")})}), []string{`"region"`, `"short"`}},
		"provider shape":     {obj(map[string]attr.Value{"components": obj(map[string]attr.Value{})}), []string{"flat"}},
		"resource_type type": {obj(map[string]attr.Value{"resource_type": types.BoolValue(true)}), []string{"resource_type"}},
		"patterns type":      {obj(map[string]attr.Value{"patterns": s("x")}), []string{"patterns"}},
		"unknown value":      {obj(map[string]attr.Value{"basename": types.StringUnknown()}), []string{"unknown"}},
	}
	for name, tc := range tests {
		_, err := layerFromValue(tc.input)
		for _, part := range tc.want {
			if err == nil || !strings.Contains(err.Error(), part) {
				t.Errorf("%s: error %v does not mention %q", name, err, part)
			}
		}
	}
}

func runFunction(t *testing.T, base attr.Value, overrides ...attr.Value) (string, *function.FuncError) {
	t.Helper()
	elements := []attr.Value{}
	elementTypes := []attr.Type{}
	for _, o := range overrides {
		elements = append(elements, types.DynamicValue(o))
		elementTypes = append(elementTypes, types.DynamicType)
	}
	response := &function.RunResponse{Result: function.NewResultData(types.StringUnknown())}
	NewNameFunction().Run(context.Background(), function.RunRequest{Arguments: function.NewArgumentsData([]attr.Value{
		types.DynamicValue(base), types.TupleValueMust(elementTypes, elements),
	})}, response)
	result, _ := response.Result.Value().(types.String)
	return result.ValueString(), response.Error
}

func TestNameFunctionRun(t *testing.T) {
	base := obj(map[string]attr.Value{"resource_type": s("azurerm_resource_group"), "basename": s("payroll"),
		"environment": obj(map[string]attr.Value{"fullname": s("production"), "shortcode": s("prd")}),
		"region":      obj(map[string]attr.Value{"fullname": s("westeurope"), "shortcode": s("we")})})

	name, err := runFunction(t, base)
	if err != nil || name != "rg-payroll-prd-we" {
		t.Fatalf("got %q, %v", name, err)
	}

	name, err = runFunction(t, base, obj(map[string]attr.Value{"basename": s("hr")}))
	if err != nil || name != "rg-hr-prd-we" {
		t.Fatalf("got %q, %v", name, err)
	}

	_, err = runFunction(t, base, obj(map[string]attr.Value{}), obj(map[string]attr.Value{"instance": types.BoolValue(true)}))
	if err == nil || err.FunctionArgument == nil || *err.FunctionArgument != 2 {
		t.Fatalf("got %+v, want an error on argument 2", err)
	}

	_, err = runFunction(t, base, obj(map[string]attr.Value{"environment": s("dev")}))
	if err == nil || !strings.Contains(err.Text, `no short value`) {
		t.Fatalf("got %+v", err)
	}
}
