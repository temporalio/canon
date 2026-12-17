# Proposal: rules that look past one package

lintx runs its rules as golangci-lint analyzers. golangci-lint caches a
package's findings by that package's files and its dependencies. A rule
whose verdict depends on other files returns stale findings from a warm
cache. lintx leaves such rules out, and commit 5852d1d removed several for
that reason.

This proposal ports them through mechanisms onelint already has:

1. Rules that read other packages or the module's layout run in a
   whole-module command.
2. Rules about CI workflows, scripts, docs and `go.mod` files run in a
   repository adapter.
3. Proto rules run as a buf plugin.
4. Rules about generated files judge the set of changed files.

`dircycles` belongs in the first group. It has the check, and this command
gives it a runner.

## Module command

Add `cmd/lintx-module`, installed with `go install`. It loads every package
in a Go module, with tests, in one process. It then runs the selected rules
over all of them and prints findings as JSON.

An adapter in `lintx-module/adapter.star` runs it once per module
(`scope: "go-module"`, phase `lint`). onelint runs adapters fresh each
time, and each verdict reflects the current module.

Most of these rules report per package and then withdraw a finding based on
the rest of the module. For example, a package variable that another package
writes is exempt from `no-package-vars`. Analysis facts flow only from a
dependency to its importers, which is the wrong direction here. The command
therefore collects a summary from each package and applies the withdrawals
after every package has run. `unused-exported` counts mentions of each
identifier across the module.

Rules are opt-in, as in the analyzer packages. The adapter takes a `rules`
list. Settings come from the adapter's `config:` mapping. With
`"inline_config": True` in the spec, onelint writes that mapping to a file and
passes it as `config.file`.

| Needs | Rules |
| --- | --- |
| Other packages' code | `config-in-main`, `discover-interfaces`, `duplicate-code`, `error-path-tested`, `explicit-dependencies`, `export-only-when-imported`, `fewer-larger-packages`, `flags-in-main`, `fuzz-parsers`, `internal-packages`, `main-wires`, `max-bytes-reader`, `no-global-loggers`, `no-package-vars`, `no-pointer-to-builtin`, `no-pointer-to-interface`, `no-pointer-to-reference-type`, `rapid-property-tests`, `rejection-tested`, `test-parallel`, `unused-exported` |
| The module's directory layout | `component-layout`, `component-root-imports`, `dircycles`, `no-sibling-dependency-imports`, `shared-mock-package`, `single-wiring-package`, `test-imports-build-tag` |
| Go code and `go.mod` | `generate-pinned`, `imports-in-gomod` |

## Repository adapter

A `lintx-repo` adapter runs `lintx-module repo` once per repository
(`scope: "module"`). Users install one binary and pin one version. The
adapter writes its file list to `config.inline_file`, and the files arrive
together in one run.

| Rule | Reads |
| --- | --- |
| `ci-race` | workflows, `Makefile` and `mise.toml`; reports on `go.mod` |
| `govulncheck-in-ci` | workflows |
| `justified-dependencies` | each `go.mod` |
| `mise-run-test-docs` | Markdown files, and `mise.toml` or `mise-tasks/test` in their directory or a parent |
| `no-repeated-test-count` | each line of workflows, makefiles, `mise.toml` and shell scripts |
| `replace-mirrored` | the root `go.mod` and every nested `go.mod` |
| `trailing-whitespace` | each text file of the configured types, Go included |

## Buf plugin

`proto-no-timestamp`, `proto-time-int64` and `proto-time-presence` check one
file at a time. They move into `cmd/buf-plugin-lintx`, built with
[bufplugin-go](https://github.com/bufbuild/bufplugin-go). A repository lists
the plugin under `plugins` in `buf.yaml` and names the rules in `lint.use`.
The existing `buf-lint` adapter then reports their findings unchanged.

bufplugin-go requires upper-case rule IDs, so `lint.use` names
`PROTO_NO_TIMESTAMP` and so on.

## Changed files

`generate-regenerated`, `proto-regenerated` and `generated-not-hand-edited`
judge which files a change touched:

- A `.proto` changed, but every `.pb.go` file stayed the same.
- A file with a `//go:generate` directive changed, but every generated file
  in its directory stayed the same.
- A generated file changed, but every generator input stayed the same.

In a changed-only run, onelint gives adapters `target.changed_paths`. A
`lintx-changes` adapter passes that list through `config.inline_file` to
`lintx-module changes`. The command reads the listed files and applies the
rules as written, including the `inputs` setting. A full run has an empty
change list, and the adapter skips it.

## Open questions

- Version skew: a source pin fixes the adapter, but users install the
  binaries themselves. onelint could give adapters their source's version.
  The adapter could then run `go run <module>/cmd/lintx-module@<version>` or
  check the installed binary's version. Failing that, the adapter's
  `install` hint names the version, and `lintx-module` reports its own
  version in its output.
- Existing violations: onelint's `new-only` setting filters golangci-lint
  findings only, and every adapter finding in an owned file is reported.
  [onelint#16](https://github.com/temporalio/onelint/pull/16) lets an
  adapter entry opt in with `new-only: true`. The changed-files adapter
  judges only changes and needs no opt-in.
- Triggers: in a changed-only run, a `go-module`
  adapter runs when a `.go` file, `go.mod` or `go.sum` changed. A change to
  `mise.toml` alone, which `generate-pinned` reads, skips it.
- Several modules: `duplicate-code` and
  `unused-exported` can only match within one module. Copies or uses across
  modules go unseen.
- Buf plugin reach: once `buf.yaml` names it, every `buf lint`
  run needs `buf-plugin-lintx` on `PATH`, in editors and CI too. The
  `buf-lint` adapter also runs only where `buf.yaml` or `buf.work.yaml`
  exists, and proto files outside a buf module go unchecked.
- Speed: loading a module with its tests on every check costs more than
  golangci-lint's cached runs. Changed-only runs still load the whole module.
- `dircycles` configuration: the lintx README shows it enabled under
  `analyzers`, but the package exports no analyzer. Here it is enabled
  through the `lintx-module` adapter's `rules` list.

## Order

1. `lintx-module` and its adapter, with `dircycles` and the rules that read
   other packages.
2. The layout rules and the Go code and `go.mod` rules.
3. The repository adapter.
4. The changed-files adapter.
5. The buf plugin.
