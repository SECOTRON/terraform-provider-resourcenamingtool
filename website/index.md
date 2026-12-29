---
title: Resource Naming Tool
description: Uniform resource names for Terraform and OpenTofu.
---

**resourcenamingtool** generates uniform resource names from patterns and components, for Terraform and OpenTofu.

**Start here:** [install](get-started/install.md) the provider, then follow the
[quick start](get-started/quickstart.md).

![How the provider works: the provider block holds your components and patterns. The resourcenamingtool_context data source reads them, a local keeps them, and generate_resource_name merges them with your overrides to render a name such as rg-payroll-prd-we for Azure, AWS or Google Cloud resources.](diagrams/architecture.light.svg#gh-light-mode-only)
![How the provider works: the provider block holds your components and patterns. The resourcenamingtool_context data source reads them, a local keeps them, and generate_resource_name merges them with your overrides to render a name such as rg-payroll-prd-we for Azure, AWS or Google Cloud resources.](diagrams/architecture.dark.svg#gh-dark-mode-only)

## What you can do

| You want to                                           | Use                                | Guide                                               |
| ----------------------------------------------------- | ---------------------------------- | --------------------------------------------------- |
| Set your defaults once                                | `provider` block                   | [Quick start](get-started/quickstart.md)            |
| Generate a name                                       | `generate_resource_name` function  | [Quick start](get-started/quickstart.md)            |
| Change one component for one name                     | an override argument               | [Patterns and layers](concepts/patterns.md)         |
| Use your own naming convention                        | `patterns`                         | [Patterns and layers](concepts/patterns.md)         |
| Name Azure, AWS or Google Cloud resources as they are | built-in patterns                  | [Built-in patterns](reference/built-in-patterns.md) |
| Move from 1.x                                         | `terraform state replace-provider` | [Upgrading from 1.x](reference/upgrade-v2.md)       |

The provider does not check a name against the cloud's naming rules.
