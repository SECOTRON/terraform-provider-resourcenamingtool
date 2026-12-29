// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package naming

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	base := func() Layer {
		return Layer{
			ResourceType: str("x"),
			Patterns:     map[string]string{"x": "{environment}[-{instance}]", "y": "y"},
			Components: map[string]Component{
				"environment": {Full: "production", Short: "prd"},
				"instance":    {Full: "01"},
			},
		}
	}
	first := base()
	override := Layer{
		Patterns: map[string]string{"x": "{environment}[-{instance}]!"},
		Components: map[string]Component{
			"environment": {Full: "dev"},
			"instance":    {},
			"enviroment":  {Full: "typo"},
		},
	}
	got := Merge(first, override)

	want := Layer{
		ResourceType: str("x"),
		Patterns:     map[string]string{"x": "{environment}[-{instance}]!", "y": "y"},
		Components: map[string]Component{
			"environment": {Full: "dev"},
			"instance":    {},
			"enviroment":  {Full: "typo"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(first, base()) {
		t.Fatalf("input changed: %+v", first)
	}

	name, err := Render(got, nil)
	check(t, name, err, "dev!", "")

	got = Merge(base(), Layer{ResourceType: str("")})
	if got.ResourceType == nil || *got.ResourceType != "" {
		t.Fatalf("empty resource type did not replace: %v", got.ResourceType)
	}

	got = Merge(base(), Layer{Components: map[string]Component{"enviroment": {Full: "typo"}}})
	if got.Components["environment"].Full != "production" {
		t.Fatalf("environment changed: %+v", got.Components["environment"])
	}
}
