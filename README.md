# terraform-provider-resourcenamingtool

[![CI](https://github.com/SECOTRON/terraform-provider-resourcenamingtool/actions/workflows/ci.yml/badge.svg)](https://github.com/SECOTRON/terraform-provider-resourcenamingtool/actions/workflows/ci.yml)
[![Registry](https://img.shields.io/badge/Terraform_Registry-secotron%2Fresourcenamingtool-blueviolet)](https://registry.terraform.io/providers/secotron/resourcenamingtool/latest)

Terraform and OpenTofu provider that generates uniform resource names from patterns and components, with built-in patterns for common Azure, AWS and Google Cloud resources.

## Requirements

Terraform or OpenTofu 1.8 or later (provider functions).

## Usage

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
```

Terraform calls provider functions without provider configuration, so the provider block is read by the
`resourcenamingtool_context` data source and passed to the function. A layer can also be written by hand or passed
to a child module; see [examples/child-module](examples/child-module).

Do not put the data source under a `depends_on`, on itself or on its module: names then become unknown during
plan and resources can be planned for replacement. Read it in the root module and pass `value` down.

## Documentation

- [Registry documentation](https://registry.terraform.io/providers/secotron/resourcenamingtool/latest/docs)
- [Built-in patterns](docs/guides/built-in-patterns.md)
- [Upgrading from 1.x](docs/guides/upgrade-v2.md)

## Pre-release versions

Open-ended constraints like `~> 2.0` never select a pre-release such as `2.0.0-beta.1`; pin it exactly.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, commit conventions, and the release process.
