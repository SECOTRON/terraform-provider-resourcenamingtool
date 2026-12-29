---
title: Patterns and layers
description: How layers merge and how a pattern renders.
---

Merges the context with the overrides, from left to right, and renders the pattern for the resource type.

## Layers

The context and every override are a layer: a flat object.

- `resource_type`: string.
- `patterns`: map of resource type to pattern.
- Every other key is a component: a string (the full value), or an object with `fullname` and optional `shortcode` and `char`.

A later component replaces the earlier one as a whole. `environment = "dev"` therefore has no `shortcode`.
`patterns` merge by resource type, and a null key is ignored. Component names are free: a key that no pattern uses
has no effect. An argument cannot be `null`: pass `{}` to add nothing, for example
`coalesce(var.overrides, {})`.

## Patterns

- `{name}` and `{name:full}` use `fullname`, `{name:short}` uses `shortcode`, `{name:char}` uses `char`.
- `{resource_type}` is the resource type.
- `[...]` is optional: it is left out when a component in it is not set or `""`. Use `""` to clear a default.
- Outside `[...]`, a missing component is an error. A set component without the requested form is always an error.

A pattern under `patterns` wins over the [built-in pattern](built-in-patterns.md).

The provider does not check the result against the cloud's naming rules.
