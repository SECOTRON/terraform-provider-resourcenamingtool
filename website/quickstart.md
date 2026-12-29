---
title: Quick start
description: Set defaults once and generate your first names.
---

Set the defaults in the provider block, read them with the data source and pass them to the function.

```hcl
terraform {
  required_version = ">= 1.8.0"
  required_providers {
    resourcenamingtool = {
      source  = "secotron/resourcenamingtool"
      version = "~> 2.0"
    }
  }
}

provider "resourcenamingtool" {
  components = {
    basename    = { fullname = "payroll" }
    environment = { fullname = "production", shortcode = "prd", char = "p" }
    region      = { fullname = "westeurope", shortcode = "we", char = "w" }
  }
  patterns = {
    "azurerm_resource_group" = "rg-{basename}-{environment:short}-{region:short}[-{instance}]"
  }
}

data "resourcenamingtool_context" "this" {}

output "resource_group_name" {
  # rg-payroll-prd-we
  value = provider::resourcenamingtool::generate_resource_name(
    data.resourcenamingtool_context.this.value,
    { resource_type = "azurerm_resource_group" },
  )
}

output "development_name" {
  # rg-payroll-dev-we-01
  value = provider::resourcenamingtool::generate_resource_name(
    data.resourcenamingtool_context.this.value,
    {
      resource_type = "azurerm_resource_group"
      environment   = { fullname = "development", shortcode = "dev" }
      instance      = "01"
    },
  )
}
```
