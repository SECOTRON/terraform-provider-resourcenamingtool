# CLAUDE.md

Guidance for Claude Code (claude.ai/code) when working with this repo.

## What this project is

Terraform and OpenTofu provider (`secotron/resourcenamingtool`): one function, `generate_resource_name`, fed by the `resourcenamingtool_context` data source. Uses [terraform-plugin-framework](https://github.com/hashicorp/terraform-plugin-framework).

## Commands

```bash
make test          # Unit tests only (TF_ACC=0)
make testacc       # Acceptance tests (TF_ACC=1, requires Terraform)
make build         # Runs test + testacc, then builds the binary
make install       # build + copy binary to GOPATH/bin + update ~/.terraformrc
make verify        # install + run terraform plan in examples/provider
make generate      # Re-generate docs (runs tfplugindocs, copywrite, terraform fmt)
make fmt           # go fmt ./...
make lint          # golangci-lint run
make clean         # remove binary, GOPATH copy, and internal/provider/.terraform

# After changes to examples/, internal/provider/descriptions/, or provider schema (*.go):
make generate      # regenerate docs — must be committed or CI generate job fails

# Run a specific test by name
go test ./internal/naming -run=TestRender -v
TF_ACC=1 go test ./internal/provider -run=TestAccName_literalDefaults -v
```

## Architecture

Terraform calls functions on a provider instance without configuration. The provider block therefore reaches the function only as a value, through the data source. There are no files, caches or global state.

- `internal/naming` — all naming logic on plain Go types: `Merge` layers, `Render` a pattern, built-in patterns (`builtin.go`). No Terraform imports.
- `internal/provider` — translation only: `provider.go` (schema, `Configure`), `context_data_source.go` (settings to layer value), `name_function.go` and `layer.go` (values to `naming` types).
- `e2e` — builds the provider and runs it under a real CLI (two aliases).

Changing a built-in pattern changes users' names: it needs a major release.

### Testing

Acceptance tests build one provider server per test (`factories()`), so tests cannot see each other's configuration. Run them on OpenTofu with `TF_ACC_TERRAFORM_PATH=$(which tofu) TF_ACC_PROVIDER_HOST=registry.opentofu.org TF_ACC_PROVIDER_NAMESPACE=hashicorp`.

### Documentation generation

`tools/tools.go` uses `//go:generate`. `make generate` rebuilds `docs/` from the schema, `internal/provider/descriptions/`, `examples/` and `templates/`.
