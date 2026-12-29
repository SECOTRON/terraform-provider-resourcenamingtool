// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package naming

import (
	"strings"
	"testing"
)

func str(s string) *string { return &s }

func baseLayer(pattern string) Layer {
	return Layer{
		ResourceType: str("x"),
		Patterns:     map[string]string{"x": pattern},
		Components: map[string]Component{
			"basename":    {Full: "payroll"},
			"environment": {Full: "production", Short: "prd", Char: "p"},
			"region":      {Full: "westeurope", Short: "we"},
		},
	}
}

func TestRender(t *testing.T) {
	tests := []struct {
		pattern, want, wantErr string
	}{
		{pattern: "{basename}-{environment}", want: "payroll-production"},
		{pattern: "{basename:full}-{environment:short}-{environment:char}", want: "payroll-prd-p"},
		{pattern: "{resource_type}-{basename}", want: "x-payroll"},
		{pattern: "vm-{basename}[-{instance}]", want: "vm-payroll"},
		{pattern: "vm[-{environment:short}-{region:short}]", want: "vm-prd-we"},
		{pattern: "vm[-{environment}-{instance}]", want: "vm"},
		{pattern: "{instance}", wantErr: `no component "instance"`},
		{pattern: "{region:char}", wantErr: `"region" has no char value`},
		{pattern: "a[-{region:char}]", wantErr: `"region" has no char value`},
		{pattern: "{basename:long}", wantErr: `unknown suffix "long"`},
		{pattern: "{resource_type:short}", wantErr: "resource_type takes no suffix"},
		{pattern: "a[-b]", wantErr: "optional part"},
		{pattern: "a[-{basename}", wantErr: "optional part"},
		{pattern: "a]", wantErr: "optional part"},
		{pattern: "[[{basename}]]", wantErr: "optional part"},
		{pattern: "a{basename", wantErr: "brace"},
		{pattern: "a}", wantErr: "brace"},
		{pattern: "[{instance}]", wantErr: "empty"},
		{pattern: "", wantErr: "empty"},
		{pattern: "a[-{instance}-{basename:long}]", wantErr: `unknown suffix "long"`},
	}
	for _, tc := range tests {
		t.Run(tc.pattern, func(t *testing.T) {
			got, err := Render(baseLayer(tc.pattern), nil)
			check(t, got, err, tc.want, tc.wantErr)
		})
	}
}

func TestRenderPatternSelection(t *testing.T) {
	for _, rt := range []*string{nil, str("")} {
		l := baseLayer("a")
		l.ResourceType = rt
		got, err := Render(l, nil)
		check(t, got, err, "", "no resource_type")
	}

	l := baseLayer("user")
	got, err := Render(l, map[string]string{"x": "builtin"})
	check(t, got, err, "user", "")

	l.Patterns = nil
	got, err = Render(l, map[string]string{"x": "builtin-{basename}"})
	check(t, got, err, "builtin-payroll", "")

	_, err = Render(l, nil)
	for _, part := range []string{`no pattern for "x"`, "patterns", "/guides/built-in-patterns"} {
		if err == nil || !strings.Contains(err.Error(), part) {
			t.Errorf("error %v does not mention %q", err, part)
		}
	}
}

func TestRenderValues(t *testing.T) {
	l := baseLayer("{basename}")
	l.Components["basename"] = Component{Full: "a[{region}]"}
	got, err := Render(l, nil)
	check(t, got, err, "a[{region}]", "")

	l = baseLayer("vm[-{instance:short}]")
	l.Components["instance"] = Component{Short: "1"}
	got, err = Render(l, nil)
	check(t, got, err, "vm", "")
}

func check(t *testing.T, got string, err error, want, wantErr string) {
	t.Helper()
	if wantErr != "" {
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("got %q, error %v; want error containing %q", got, err, wantErr)
		}
		return
	}
	if err != nil || got != want {
		t.Fatalf("got %q, error %v; want %q", got, err, want)
	}
}
