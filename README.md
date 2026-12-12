# ❖ lintx

lintx provides Go analyzers and Starlark adapters that run linters and
formatters for [onelint](https://github.com/temporalio/onelint).

## Install and pin

Use onelint 0.31 or later. The lintx presets declare this minimum in
`requires`. Install onelint and run `onelint init` in your Git repository.

```sh
go install github.com/temporalio/onelint@latest
onelint init
```

Keep the `version` that `onelint init` writes to `.onelint.yaml`. Pin lintx
under `sources`. This example for a Go-only repository enables `test_specific_error`,
which checks tests that assert only the presence of an error. Replace
`<version>` with the lintx release tag you want, including its leading `v`.

```yaml
version: 0.31.0

sources:
  lintx: github.com/temporalio/lintx@<version>

formatters:
  golangci-lint: false

linters:
  golangci-lint:
    checks:
      lintx/risk:
        analyzers:
          test_specific_error: true
```

Run `onelint config` to see the effective configuration and `onelint check`
to check your repository.

## Topics and classes

Go analyzer packages are grouped by topic under `golangci-lint/`. Use
`lintx/<topic>` under `linters.golangci-lint.checks`. The source guide is
recorded on the `Source:` line of the analyzer's documentation. Keys use
the topic and analyzer name.

| Topic | Rules | Subject |
| --- | ---: | --- |
| [`api`](golangci-lint/api) | 21 | Constructors, interfaces, and exported APIs |
| [`build`](golangci-lint/build) | 2 | Build constraints on tests and test helpers |
| [`concurrency`](golangci-lint/concurrency) | 32 | Goroutines, channels, locks, and synchronization |
| [`context`](golangci-lint/context) | 7 | Context types, keys, and propagation |
| [`docs`](golangci-lint/docs) | 7 | Package documentation and source comments |
| [`errors`](golangci-lint/errors) | 17 | Error handling, wrapping, and propagation |
| [`http`](golangci-lint/http) | 13 | HTTP clients, servers, handlers, and JSON |
| [`idioms`](golangci-lint/idioms) | 14 | Go expressions, control flow, and function layout |
| [`layering`](golangci-lint/layering) | 9 | Package boundaries and import dependencies |
| [`logging`](golangci-lint/logging) | 3 | Log messages and structured keys |
| [`naming`](golangci-lint/naming) | 5 | Names for packages, variables, and getters |
| [`options`](golangci-lint/options) | 7 | Options structs, defaults, and required parameters |
| [`program`](golangci-lint/program) | 4 | Program entry points, signals, and exit behavior |
| [`proto`](golangci-lint/proto) | 8 | Protocol buffer APIs, messages, and conversion |
| [`security`](golangci-lint/security) | 3 | Cryptography, randomness, and secret comparison |
| [`testing`](golangci-lint/testing) | 24 | Tests, assertions, benchmarks, and test infrastructure |
| [`time`](golangci-lint/time) | 6 | Timestamps, durations, and clocks |

From a module that includes lintx, list a topic's rules with
`go doc github.com/temporalio/lintx/golangci-lint/<topic>`.

Each analyzer has one class. Findings start with the class in brackets,
as in `[bug] ...`. Class describes a finding and has no role in a key.

| Class | Rules | Test |
| --- | ---: | --- |
| `bug` | 38 | The flagged pattern is wrong or insecure whenever it runs. |
| `risk` | 38 | The pattern works today but hurts under an extra condition, such as load, change, or failure. |
| `design` | 49 | Breaking the rule changes how code can be tested, built, imported, or reused. |
| `style` | 57 | Behavior stays the same. Only readability or consistency changes. |

## Presets

Add a preset to `extends` in `.onelint.yaml`.

```yaml
extends:
  - lintx/standard-go
```

| Preset | What it configures |
| --- | --- |
| [`lintx/standard-go`](presets/standard-go.yaml) | Go formatting with gci and gofumpt. Selected golangci-lint checks, errortype, workflowcheck, and the lintx rules `channel_direction`, `errorf_wrap_last`, `format_quote_verb`, `package_generic_name`, and `signature_layout`. |
| [`lintx/standard`](presets/standard.yaml) | Everything in `standard-go`, plus `time_historical_offset`, `time_skipped_duration_once`, and `time_domain_mixing`, all lintx tool adapters, and onelint's gofix and gomodtidy adapters. It offers NilAway as an opt-in. |
| [`lintx/strict`](presets/strict.yaml) | Inherits `standard` with the same checks and settings. |

`standard` and `strict` fail to load with section-directory lookup.
`standard` uses `onelint/gofix` and `onelint/gomodtidy`.
The section-relative keys are `onelint/gofix` and `onelint/gomodtidy`.

The NilAway offer uses `nilaway/.` under `linters.golangci-lint.checks`.
Set it to `true` to opt in. Set `new-only: true` under
`linters.golangci-lint` to limit findings to changed code.

## Enable or disable analyzers

Under `linters.golangci-lint.checks`, use the topic key and list rules by
analyzer name under `analyzers`. Set each rule to `true` or `false`. To
enable a whole topic, list all its analyzers and set each to `true`.

Set a topic key to `false` to disable the package. To change a preset
value, name the preset in an override comment. Find its name in
`onelint config`.

```yaml
linters:
  golangci-lint:
    checks:
      lintx/style:
        analyzers:
          errorf_wrap_last: false # onelint:override lintx/standard-go
          format_quote_verb: false # onelint:override lintx/standard-go
          signature_layout: false # onelint:override lintx/standard-go
```

## Tool adapters

Enable adapters directly under `linters` or `formatters`. Install the
programs they run on `PATH`. The Buf adapters both run `buf`.

- Linters in [`linters/`](linters) are `actionlint`, `buf-lint`,
  `hadolint`, and `shellcheck`. They report the wrapped tool's findings.
- Formatters in [`formatters/`](formatters) are `buf-format`, `buildifier`,
  and `shfmt`. They make style changes.

```yaml
formatters:
  lintx/shfmt: true

linters:
  lintx/shellcheck: true
```

Adapters live outside the analyzer topics and have no class label.

## Settings

Put settings under the analyzer's `settings` key. Setting keys are analyzer
flag names. Rules that use lintx's settings helper read their flags when
they first run. onelint turns a YAML list of scalars into a comma-separated
flag value. It encodes mappings and lists containing mappings or lists as
JSON. Use a quoted JSON string for a flag that expects a JSON array of scalars.

```yaml
linters:
  golangci-lint:
    checks:
      lintx/design:
        analyzers:
          import_layer_direction:
            settings:
              layers:
                - name: analyze
                  paths: ["golangci-lint/**"]
                - name: shared
                  paths: ["internal/**"]
```

For preset overrides, `exclude`, and `new-only`, see
[onelint configuration](https://github.com/temporalio/onelint#configuration).

## Suppression comments

onelint registers each enabled analyzer as a golangci-lint linter using its
analyzer name. Use `//nolint:errorf_wrap_last` to suppress that rule.
golangci-lint also handles `//nolint` and `//nolint:all`.

A rule that mirrors another check honors that check's directives. For
example, `context_key_type` honors `//nolint:revive`,
`//revive:disable-next-line:context-keys-type`, and
`//lint:ignore SA1029 reason`. Staticcheck also accepts
`//lint:file-ignore` with the check name and a reason. lintx drops the
mirrored finding before golangci-lint sees it. Use one linter name for the
finding so `nolintlint` sees a used directive. If only lintx reports the
finding, use the lintx analyzer name.

## Upgrading from 1.x

This release changes Go import paths and onelint keys. Move each rule
from `lintx/<old-package>` to `lintx/<topic>` under
`linters.golangci-lint.checks`. Use its current analyzer name and existing settings. For Go
imports, replace `github.com/temporalio/lintx/<old-package>` with
`github.com/temporalio/lintx/golangci-lint/<topic>`. The package moves
have no migration entries.

Replace `lintx/presets/go` in `extends` with `lintx/standard-go`.
Use `# onelint:override lintx/standard-go` for overrides of that preset.
The preset rename has an entry in [`migrations.yaml`](migrations.yaml).
Use `lintx/standard` and `lintx/strict` for the other two presets.

| Old package | Topics |
| --- | --- |
| `bourgon` | api, concurrency, logging, testing |
| `cheney` | api, concurrency, docs, errors, idioms, naming |
| `codereview` | api, concurrency, context, docs, errors, idioms, testing |
| `conventions` | api, concurrency, context, docs, errors, layering, options, proto |
| `correctness` | concurrency, errors, idioms, logging, proto, testing |
| `dircycles` | layering |
| `edwards` | context, http |
| `googlestyle` | api, concurrency, errors, idioms, naming, testing, time |
| `hygiene` | concurrency, docs, idioms, testing |
| `johnson` | layering |
| `kennedy` | api, layering, program |
| `opaqueerrors` | errors |
| `parsedbounds` | idioms |
| `repoconventions` | build, idioms, testing, time |
| `ryer` | http, idioms, program, testing |
| `structure` | idioms |
| `temporal-testx` | testing |
| `testconventions` | build, docs, testing, time |
| `valsorda` | security |

Some rule names changed. Use the rename table in the release notes. Rule
flag defaults are unchanged.
The former `dircycles` package's Go check moved to `layering`, which also
exports the `import_directory_cycles` analyzer. If you are upgrading
from v1.6.0, remove
`functional_options`, `info_debug_only`, `interface_in_consumer`, and
`no_assertion_library` if configured. The default `todo_format` pattern now
accepts any HTTPS ticket URL.

Read the release notes, update the lintx pin, then run `onelint config`
and `onelint check`. [lintx releases](https://github.com/temporalio/lintx/releases)

## Writing for lintx

### Package layout

The repository mirrors onelint's configuration sections. Each alias key
is relative to its section directory.

| Directory | Contents | Example key |
| --- | --- | --- |
| [`golangci-lint/`](golangci-lint) | Go analyzer packages | `lintx/testing` under `linters.golangci-lint.checks` |
| [`linters/`](linters) | Starlark linter adapters | `lintx/shellcheck` under `linters` |
| [`formatters/`](formatters) | Starlark formatter adapters | `lintx/shfmt` under `formatters` |
| [`presets/`](presets) | Shared YAML configuration | `lintx/standard` under `extends` |
| [`internal/`](internal) | Shared implementation and test helpers | |
| [`tests/`](tests) | Cross-package analyzer and preset tests | |

### Add an analyzer

Add a definition to `definitions()` in the topic's `analyzers.go`. These
definitions build the exported `Analyzers` slice of `*analysis.Analyzer`.

Set `ID`, `Source`, `Summary`, `Class`, and `Family` in
[`rule.Info`](internal/rule/rule.go). Use a kebab-case ID, one of the
class constants, and the topic name as `Family`. Analyzer names use
underscores in place of hyphens. Choose a lowercase name that is distinct
from other checks, linters, and formatters. Avoid names beginning with `all`.

Use a [`syntax.Definition`](internal/syntax/definitions.go) with `Details`
and a `Check` function for a simple rule. Use `syntax.Configured` for a rule
that needs options. If you supply a custom analyzer through `Build`, include
the class and source in its `Doc` using the documentation helpers in
[`internal/syntax`](internal/syntax). Add the analyzer's name and summary
to the package comment in `doc.go`. If it mirrors a check, record the
check in `rule.Info.Mirrors`.

### Add tests

Put tests in the topic package and fixtures in its `testdata/` directory.
Use [`internal/ruletest`](internal/ruletest) for `// want` fixtures,
catalog checks, and mirrored suppressions. For test suites, put cases in
methods and call `parallelsuite.Run` from the top-level test.

Put cross-package tests in the separate [`tests/`](tests) module. Update `expectedAnalyzerCount` in
[`tests/analyzers_test.go`](tests/analyzers_test.go) if you add or remove
a rule. Run `make test` to test both modules.

### Edit adapters and presets

Put the Starlark definition in `linters/<tool>/adapter.star` or
`formatters/<tool>/adapter.star`. Set its phase, declare its options, and
define how it runs and reports findings.
[onelint adapter tutorial](https://github.com/temporalio/onelint/blob/main/docs/adapters.md)

Edit `presets/*.yaml` to change shared configuration. Keep source,
formatter, check, and analyzer keys sorted. Run
`go -C tests test -run '^TestPresets$' .` to check preset definitions
and analyzer names.

Run `make validate` with a development build of onelint to check that the
presets and adapters resolve. Run `make test-adapters` to test adapters
with recorded tool output. These tests need only onelint.

### Release

Run the [Release workflow](.github/workflows/release.yml) from the
default branch with the Go module version to publish, such as a
`v1.N.0` minor release. It checks that `go.mod` is tidy, runs
`make test` and `go vet ./...`, and creates the tag and GitHub release.
Describe configuration changes in the release notes.
