// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package provider

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"terraform-provider-resourcenamingtool/internal/naming"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Keys of a layer that are not components.
const (
	resourceTypeKey = "resource_type"
	patternsKey     = "patterns"
)

var errUnknownValue = errors.New("value is unknown")

// unwrap removes dynamic wrappers. It returns nil for a null value.
func unwrap(v attr.Value) (attr.Value, error) {
	for {
		if v == nil || v.IsNull() {
			return nil, nil
		}
		if v.IsUnknown() {
			return nil, errUnknownValue
		}
		dynamic, ok := v.(types.Dynamic)
		if !ok {
			return v, nil
		}
		v = dynamic.UnderlyingValue()
	}
}

// entries returns the keys and values of an object or a map.
func entries(v attr.Value) (map[string]attr.Value, bool) {
	switch value := v.(type) {
	case types.Object:
		return value.Attributes(), true
	case types.Map:
		return value.Elements(), true
	}
	return nil, false
}

// optionalString reads a string. ok is false for null.
func optionalString(v attr.Value, what string) (value string, ok bool, err error) {
	v, err = unwrap(v)
	if err != nil || v == nil {
		if err != nil {
			err = fmt.Errorf("%s: %w", what, err)
		}
		return "", false, err
	}
	str, isString := v.(types.String)
	if !isString {
		return "", false, fmt.Errorf("%s must be a string: quote it, for example \"01\"", what)
	}
	return str.ValueString(), true, nil
}

// layerFromValue converts a Terraform value to a naming layer. Keys are read in
// order so that the same input always reports the same error.
func layerFromValue(v attr.Value) (naming.Layer, error) {
	layer := naming.Layer{Patterns: map[string]string{}, Components: map[string]naming.Component{}}
	v, err := unwrap(v)
	if err != nil || v == nil {
		return layer, err
	}
	values, ok := entries(v)
	if !ok {
		return layer, errors.New("a layer must be an object")
	}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		value, err := unwrap(values[key])
		if err != nil {
			return layer, fmt.Errorf("%q: %w", key, err)
		}
		if value == nil {
			continue
		}
		switch key {
		case resourceTypeKey:
			resourceType, _, err := optionalString(value, resourceTypeKey)
			if err != nil {
				return layer, err
			}
			layer.ResourceType = &resourceType
		case patternsKey:
			if err := readPatterns(value, layer.Patterns); err != nil {
				return layer, err
			}
		case "components":
			return layer, errors.New(`"components" is not a layer key: layers are flat, put each component at the top level`)
		default:
			component, err := componentFromValue(key, value)
			if err != nil {
				return layer, err
			}
			layer.Components[key] = component
		}
	}
	return layer, nil
}

func readPatterns(v attr.Value, into map[string]string) error {
	values, ok := entries(v)
	if !ok {
		return errors.New("patterns must be a map of resource type to pattern")
	}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		pattern, set, err := optionalString(values[key], fmt.Sprintf("patterns[%q]", key))
		if err != nil {
			return err
		}
		if set {
			into[key] = pattern
		}
	}
	return nil
}

func componentFromValue(name string, v attr.Value) (naming.Component, error) {
	var component naming.Component
	if str, ok := v.(types.String); ok {
		component.Full = str.ValueString()
		return component, nil
	}
	values, ok := entries(v)
	if !ok {
		return component, fmt.Errorf("component %q must be a string or an object: quote it, for example \"01\"", name)
	}
	if _, ok := values["fullname"]; !ok {
		return component, fmt.Errorf("component %q needs a fullname", name)
	}
	fields := map[string]*string{"fullname": &component.Full, "shortcode": &component.Short, "char": &component.Char}
	for _, key := range slices.Sorted(maps.Keys(values)) {
		target, ok := fields[key]
		if !ok {
			return component, fmt.Errorf("component %q has unknown key %q: use fullname, shortcode or char", name, key)
		}
		value, _, err := optionalString(values[key], fmt.Sprintf("component %q %s", name, key))
		if err != nil {
			return component, err
		}
		*target = value
	}
	return component, nil
}
