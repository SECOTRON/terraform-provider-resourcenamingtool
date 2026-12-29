// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package naming

import (
	"errors"
	"fmt"
	"strings"
)

const (
	resourceTypeName = "resource_type"
	builtinGuide     = "https://registry.terraform.io/providers/secotron/resourcenamingtool/latest/docs/guides/built-in-patterns"
)

// Render returns the name for the layer's resource type. A pattern in the layer
// wins over the built-in one.
func Render(l Layer, builtins map[string]string) (string, error) {
	if l.ResourceType == nil || *l.ResourceType == "" {
		return "", errors.New("no resource_type: set it in the provider block or in an override")
	}
	resourceType := *l.ResourceType
	pattern, ok := l.Patterns[resourceType]
	if !ok {
		pattern, ok = builtins[resourceType]
	}
	if !ok {
		return "", fmt.Errorf("no pattern for %q: add one under patterns, or use a built-in resource type (%s)", resourceType, builtinGuide)
	}
	name, err := renderPattern(pattern, resourceType, l.Components)
	if err != nil {
		return "", fmt.Errorf("pattern %q: %w", pattern, err)
	}
	return name, nil
}

// renderPattern walks the pattern once, so inserted values are never expanded again.
func renderPattern(pattern, resourceType string, components map[string]Component) (string, error) {
	var out, part strings.Builder
	var inPart, hasPlaceholder, unset bool

	for i := 0; i < len(pattern); i++ {
		target := &out
		if inPart {
			target = &part
		}
		switch c := pattern[i]; c {
		case '[':
			if inPart {
				return "", errors.New("optional part inside another optional part")
			}
			inPart, hasPlaceholder, unset = true, false, false
			part.Reset()
		case ']':
			if !inPart {
				return "", errors.New(`"]" without "[": unbalanced optional part`)
			}
			if !hasPlaceholder {
				return "", errors.New("optional part without a placeholder")
			}
			if !unset {
				out.WriteString(part.String())
			}
			inPart = false
		case '}':
			return "", errors.New(`unmatched brace "}"`)
		case '{':
			end := strings.IndexAny(pattern[i+1:], "{}[]")
			if end < 0 || pattern[i+1+end] != '}' {
				if inPart && !strings.Contains(pattern[i:], "]") {
					return "", errors.New(`"[" without "]": unbalanced optional part`)
				}
				return "", errors.New(`unmatched brace "{"`)
			}
			token := pattern[i+1 : i+1+end]
			i += end + 1
			value, set, err := resolve(token, resourceType, components)
			if err != nil {
				return "", err
			}
			hasPlaceholder = true
			if !set {
				name, _, _ := strings.Cut(token, ":")
				if !inPart {
					return "", fmt.Errorf("no component %q: set it or make it optional with [...]", name)
				}
				unset = true
			}
			target.WriteString(value)
		default:
			target.WriteByte(c)
		}
	}
	if inPart {
		return "", errors.New(`"[" without "]": unbalanced optional part`)
	}
	if out.Len() == 0 {
		return "", errors.New("the name is empty")
	}
	return out.String(), nil
}

// resolve returns the value of one placeholder. set is false when its component
// is not set; a set component that lacks the requested form is an error.
func resolve(token, resourceType string, components map[string]Component) (value string, set bool, err error) {
	name, suffix, hasSuffix := strings.Cut(token, ":")
	if name == resourceTypeName {
		if hasSuffix {
			return "", false, errors.New("resource_type takes no suffix")
		}
		return resourceType, true, nil
	}
	if hasSuffix && suffix != "full" && suffix != "short" && suffix != "char" {
		return "", false, fmt.Errorf("unknown suffix %q in {%s}: use full, short or char", suffix, token)
	}
	component := components[name]
	if component.Full == "" {
		return "", false, nil
	}
	switch suffix {
	case "short":
		value = component.Short
	case "char":
		value = component.Char
	default:
		return component.Full, true, nil
	}
	if value == "" {
		return "", false, fmt.Errorf("component %q has no %s value", name, suffix)
	}
	return value, true, nil
}
