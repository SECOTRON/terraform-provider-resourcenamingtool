// Copyright Thomas Geens 2025, 2026
// SPDX-License-Identifier: MIT

package naming

import "maps"

// Merge combines layers from left to right. A later component replaces the
// earlier one as a whole; patterns merge key by key. The inputs are not changed.
func Merge(layers ...Layer) Layer {
	merged := Layer{Patterns: map[string]string{}, Components: map[string]Component{}}
	for _, l := range layers {
		if l.ResourceType != nil {
			merged.ResourceType = l.ResourceType
		}
		maps.Copy(merged.Patterns, l.Patterns)
		maps.Copy(merged.Components, l.Components)
	}
	return merged
}
