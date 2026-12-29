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

# Name the context once and reuse it in every call.
locals {
  naming = data.resourcenamingtool_context.this.value
}

output "resource_group_name" {
  # rg-payroll-prd-we
  value = provider::resourcenamingtool::generate_resource_name(
    local.naming,
    { resource_type = "azurerm_resource_group" },
  )
}

output "development_name" {
  # rg-payroll-dev-we-01
  value = provider::resourcenamingtool::generate_resource_name(
    local.naming,
    {
      resource_type = "azurerm_resource_group"
      environment   = { fullname = "development", shortcode = "dev" }
      instance      = "01"
    },
  )
}
