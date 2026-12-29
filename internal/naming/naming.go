// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

// Package naming renders resource names from patterns and layers of components.
// It knows nothing about Terraform.
package naming

// Component is one named part of a resource name. Full == "" means not set.
type Component struct{ Full, Short, Char string }

// Layer is a set of naming settings. A nil ResourceType means not given.
type Layer struct {
	ResourceType *string
	Patterns     map[string]string
	Components   map[string]Component
}
