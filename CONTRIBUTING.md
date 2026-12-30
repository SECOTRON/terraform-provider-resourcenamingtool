# Contributing

## Development setup

Requires [Homebrew](https://brew.sh) (macOS) and [Go](https://go.dev).

```bash
make setup   # brew bundle + trunk install + git aliases
```

This installs all required tools (`go`, `terraform`, `golangci-lint`, `gh`, `trunk`) and wires up the repo-local git aliases in `.gitconfig`.

## Commit conventions

[Conventional Commits](https://www.conventionalcommits.org), Angular style: `type(scope): description`. The PR title is checked in CI, and commit messages drive the changelog and the version.

| Type                                              | Release |
| ------------------------------------------------- | ------- |
| `feat`                                            | minor   |
| `fix`, `perf`, `revert`, `refactor`, `chore`      | patch   |
| `docs`, `ci`, `test`, `build`                     | none    |
| `!` after the type, or a `BREAKING CHANGE` footer | major   |

Changes under `.github/`, `.trunk/`, `.vscode/`, `tools/` and `specs/` never cut a release. Dependencies shipped in the binary are updated as `fix(deps)`.

## Pull requests

Branch from `main`. The `CI gate` check must pass. Merge with rebase (preferred) or squash.

## Releases

[release-please](https://github.com/googleapis/release-please) keeps a release PR open from the commits on `main`. Merging it updates `CHANGELOG.md`, creates the tag (`vX.Y.Z`) and a draft release. [GoReleaser](https://goreleaser.com) then builds, signs, uploads and publishes it.

For a pre-release, add a `Release-As: 2.0.0-beta.1` footer to a commit on `main`. Open-ended constraints like `~> 1.0` never select a pre-release; users pin it exactly.

Repository settings needed:

- secrets `GPG_PRIVATE_KEY` and `GPG_PASSPHRASE` in the `release-signing` environment (only `main` may use it), variable `GPG_FINGERPRINT`
- secret `RELEASE_TOKEN`: a fine-grained token for this repository with contents and pull request write access. Without it the release PR does not trigger CI.
- the rulesets in [`.github/rulesets/`](.github/rulesets)

## Guides and diagrams

The guides in `website/` follow the other products on docs.secotron.eu. Keep a page short: one sentence, a diagram if
there is a flow or a decision, one example, then a table. Attributes are described in the generated reference, not here.

A diagram is one `website/diagrams/<name>.drawio`. Draw only its `dark` page, in the colours listed in
`scripts/diagrams.py`, then run `make diagrams` and show both versions:

```md
![What the diagram says](../diagrams/<name>.light.svg#gh-light-mode-only)
![What the diagram says](../diagrams/<name>.dark.svg#gh-dark-mode-only)
```

`make docs-check` verifies the pages and the diagrams; CI runs it.

## Running tests

```bash
make test      # unit tests (TF_ACC=0)
make testacc   # acceptance tests (TF_ACC=1, requires Terraform or OpenTofu)
make lint      # golangci-lint
make generate  # regenerate docs — commit the result
```

## Workflow credentials

Release and docs workflows use short-lived tokens of two GitHub Apps owned by SECOTRON. The apps trust the workflow itself
(workload federation, a GitHub public preview), so no private key is stored. Without an app they fall back
to the tokens `RELEASE_TOKEN` and `DOCS_DISPATCH_TOKEN`.

| App           | Installed on                  | Permissions                                     | Set in this repository           |
| ------------- | ----------------------------- | ----------------------------------------------- | -------------------------------- |
| release       | the repositories that release | Contents, Pull requests, Issues: read and write | variable `RELEASE_APP_CLIENT_ID` |
| docs-dispatch | `SECOTRON/docs` only          | Contents: read and write                        | variable `DOCS_APP_CLIENT_ID`    |

Each app has one workload federation policy per repository (app settings, Credentials, Workload federation), with
issuer GitHub Actions and branch `main`:

| App           | Workflow file                         | Events                      | `environment` claim |
| ------------- | ------------------------------------- | --------------------------- | ------------------- |
| release       | `.github/workflows/release.yml`       | `push`                      | `release-app`       |
| docs-dispatch | `.github/workflows/docs-dispatch.yml` | `push`, `workflow_dispatch` | `docs-dispatch`     |

Change the policy together with a workflow file name, branch or environment. A run that matches no policy fails; it
does not fall back to the token. Both environments allow only `main`.

The release signing key (GPG) does expire: the maintainers keep a calendar reminder six months ahead.
