---
title: Upgrading from 1.x
description: Move from thomasgeens/resourcenamingtool 1.x to 2.0.
---

**Compare names before you apply.** A changed name can force Terraform to replace a resource. Keep the 1.x
outputs, upgrade on a branch, and check that `plan` shows no replacements you did not intend.

![Upgrading from 1.x: change the source, run state replace-provider and init, change the configuration and patterns, then run plan. If plan shows a replacement, set shortcode and char to the values your names have today and plan again. Apply only when no unintended replacement is left.](../diagrams/upgrade.light.svg#gh-light-mode-only)
![Upgrading from 1.x: change the source, run state replace-provider and init, change the configuration and patterns, then run plan. If plan shows a replacement, set shortcode and char to the values your names have today and plan again. Apply only when no unintended replacement is left.](../diagrams/upgrade.dark.svg#gh-dark-mode-only)

## 1. Change the source

```hcl
terraform {
  required_providers {
    resourcenamingtool = {
      source  = "secotron/resourcenamingtool"
      version = "~> 2.0"
    }
  }
}
```

Then move the state and initialise again (use `tofu` for OpenTofu):

```bash
terraform state replace-provider thomasgeens/resourcenamingtool secotron/resourcenamingtool
terraform init -upgrade
```

## 2. Change the configuration

| 1.x                                                             | 2.0                                            |
| --------------------------------------------------------------- | ---------------------------------------------- |
| `default_resource_type = { fullname = "x", ... }`               | `resource_type = "x"`                          |
| `default_basename`, `default_environment`, ... (`default_NAME`) | `components = { NAME = { ... } }`              |
| `additional_components` with `"NAME.fullname"` keys             | `components = { NAME = { fullname = "..." } }` |
| `additional_naming_patterns`                                    | `patterns`                                     |
| `provider_instance_id`                                          | removed: use provider aliases                  |
| `data "resourcenamingtool_status"`                              | `data "resourcenamingtool_context"`            |

`fullname` is required; `shortcode` and `char` are now optional.

The function takes layers instead of a list of parameters:

```hcl
# 1.x
value = provider::resourcenamingtool::generate_resource_name([{
  resource_type = { fullname = "azurerm_resource_group" }
}])

# 2.0
value = provider::resourcenamingtool::generate_resource_name(
  data.resourcenamingtool_context.this.value,
  { resource_type = "azurerm_resource_group" },
)
```

## 3. Change your patterns

The short placeholders are gone. Replace each with the form that 1.x used:

| 1.x           | 2.0                    |
| ------------- | ---------------------- |
| `{env}`       | `{environment:short}`  |
| `{e}`         | `{environment:char}`   |
| `{loc}`       | `{region:short}`       |
| `{r}`         | `{region:char}`        |
| `{inst}`      | `{instance}`           |
| `{i}`         | `{instance:char}`      |
| `{org}`       | `{organization:short}` |
| `{o}`         | `{organization:char}`  |
| `{bu}`        | `{business_unit:char}` |
| `{cc}`        | `{cost_center:char}`   |
| `{proj}`      | `{project}`            |
| `{p}`         | `{project:char}`       |
| `{app}`       | `{application:short}`  |
| `{a}`         | `{application:char}`   |
| `{wl}`, `{w}` | `{workload:char}`      |
| `{sub}`       | `{subscription:short}` |
| `{s}`         | `{subscription:char}`  |
| `{d}`         | `{domain:char}`        |
| `{crit}`      | `{criticality}`        |
| `{c}`         | `{criticality:char}`   |
| `{init}`      | `{initiative}`         |
| `{sol}`       | `{solution:short}`     |

## What behaves differently

- When `shortcode` was empty, 1.x used the first three characters of `fullname` for provider defaults, and the
  full value for call-time parameters. When `char` was empty it used the first letter. 2.0 reports an error
  instead: set `shortcode` and `char` to the value your names have today.
- 1.x rejected names shorter than three characters. 2.0 only rejects an empty name.
- A missing component is an error. Put it in `[...]` if it is optional.
- [Built-in patterns](built-in-patterns.md) are now active.

## Built-in patterns that differ from the 1.x text

| Resource type                    | 1.x                                                | 2.0                                                    | Why                                  |
| -------------------------------- | -------------------------------------------------- | ------------------------------------------------------ | ------------------------------------ |
| `aws_security_group`             | `sg-{basename}-{environment:short}-{region:short}` | `secgrp-{basename}-{environment:short}-{region:short}` | a group name cannot start with `sg-` |
| `google_bigquery_dataset`        | `bq-ds-{basename}-{environment:short}`             | `bq_ds_{basename}_{environment:short}`                 | hyphens are not allowed              |
| `google_project_iam_custom_role` | `role-{basename}-{environment:short}`              | `role_{basename}_{environment:short}`                  | hyphens are not allowed in a role ID |

Built-in patterns that use `{instance}` now treat it as optional.
