Generates uniform resource names from patterns and components, on Terraform and OpenTofu 1.8 and later.

Terraform calls provider functions without provider configuration. The provider block is therefore read by the
`resourcenamingtool_context` data source, and its `value` is passed to the `generate_resource_name` function.

Upgrading from 1.x? Read the [upgrade guide](guides/upgrade-v2).
