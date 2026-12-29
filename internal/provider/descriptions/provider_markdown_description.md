Generates uniform resource names from patterns and components, on Terraform and OpenTofu 1.8 and later.

Terraform calls provider functions without provider configuration. The provider block is therefore read by the
`resourcenamingtool_context` data source, and its `value` is passed to the `generate_resource_name` function.

## Read the context in the root module

Do not put the data source under a `depends_on`, on itself or on the module that contains it. Terraform then reads
it during apply whenever the dependency changes, every name built from it becomes `(known after apply)`, and
resources whose name forces replacement are planned for replacement. Read it in the root module and pass `value`
to child modules.

Settings in the provider block must be known at plan time. Pass later values as a function override.

Upgrading from 1.x? Read the [upgrade guide](guides/upgrade-v2).
