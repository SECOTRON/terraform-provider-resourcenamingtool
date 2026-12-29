# A module that only calls the function needs no provider block.
terraform {
  required_version = ">= 1.8.0"
  required_providers {
    resourcenamingtool = {
      source  = "secotron/resourcenamingtool"
      version = "~> 2.0"
    }
  }
}

variable "naming" {
  type        = any
  description = "Naming layer from the caller."
}

output "name" {
  value = provider::resourcenamingtool::generate_resource_name(var.naming, { resource_type = "azurerm_resource_group" })
}
