// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package naming

import (
	"os"
	"strings"
	"testing"
)

func sampleLayer(resourceType string, withInstance bool) Layer {
	components := map[string]Component{
		"basename":    {Full: "app"},
		"environment": {Full: "production", Short: "prd", Char: "p"},
		"region":      {Full: "westeurope", Short: "we", Char: "w"},
		"version":     {Full: "v1"},
	}
	if withInstance {
		components["instance"] = Component{Full: "01"}
	}
	return Layer{ResourceType: &resourceType, Components: components}
}

func TestBuiltins(t *testing.T) {
	all := Builtins()
	counts := map[string]int{}
	for key := range all {
		prefix, _, _ := strings.Cut(key, "_")
		counts[prefix]++
	}
	if len(all) != 119 || counts["azurerm"] != 36 || counts["aws"] != 35 || counts["google"] != 48 {
		t.Fatalf("got %d patterns, %v", len(all), counts)
	}

	guides := map[string]string{}
	for _, path := range []string{"../../templates/guides/built-in-patterns.md", "../../website/reference/built-in-patterns.md"} {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		guides[path] = string(content)
	}
	withOptionalInstance := 0
	for key, pattern := range all {
		if _, err := Render(sampleLayer(key, true), all); err != nil {
			t.Errorf("%s: %v", key, err)
		}
		if strings.Contains(pattern, "{instance}") {
			withOptionalInstance++
			name, err := Render(sampleLayer(key, false), all)
			if err != nil || strings.HasSuffix(name, "-") || strings.Contains(name, "--") {
				t.Errorf("%s without instance: %q, %v", key, name, err)
			}
		}
		for path, guide := range guides {
			if !strings.Contains(guide, "| `"+key+"` | `"+pattern+"` |") && !strings.Contains(strings.Join(strings.Fields(guide), " "), "| `"+key+"` | `"+pattern+"` |") {
				t.Errorf("%s: pattern is missing or outdated in %s", key, path)
			}
		}
	}
	if withOptionalInstance != 7 {
		t.Errorf("patterns using instance: %d, want 7", withOptionalInstance)
	}

	all["aws_vpc"] = "changed"
	if Builtins()["aws_vpc"] == "changed" {
		t.Error("Builtins returns shared state")
	}
}
