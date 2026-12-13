# canon

canon provides Go analyzers and Starlark adapters for [onelint](https://github.com/temporalio/onelint).

The project was called lintx through v1.7.0. The [old repository URL](https://github.com/temporalio/lintx)
redirects to the canon repository. The Go module path is now
`github.com/temporalio/canon`.

In `.onelint.yaml`, rename the source alias to `canon` and change
`lintx/...` keys and references to `canon/...`. Pin a release published
under the new module path with `canon: github.com/temporalio/canon@<version>`.

| Configuration | Before | After |
| --- | --- | --- |
| `sources` | `lintx: github.com/temporalio/lintx@<version>` | `canon: github.com/temporalio/canon@<version>` |
| `extends` | `- lintx/standard-go` | `- canon/standard-go` |
| Class key | `lintx/style:` | `canon/style:` |

The preset names are now `canon/standard`, `canon/standard-go`, and
`canon/strict`. Use the new names in override comments as well.

## Install and pin

Use onelint 0.31 or later. Run `onelint init` in your Git repository and
keep the `version` it writes to `.onelint.yaml`. Pin canon under
`sources`. Replace `<version>` with the canon release tag, including its
leading `v`.

This example enables `test_specific_error`, which checks tests that
assert only the presence of an error.

```yaml
version: 0.31.0

sources:
  canon: github.com/temporalio/canon@<version>

formatters:
  golangci-lint: false

linters:
  golangci-lint:
    checks:
      canon/risk:
        analyzers:
          test_specific_error: true
```

Run `onelint config` to see the effective configuration and
`onelint check` to check your repository.

## Analyzer classes

The four Go analyzer packages live under `golangci-lint/`. Class describes
the consequence of breaking a rule.

| Package | onelint key | Class |
| --- | --- | --- |
| [`bug`](golangci-lint/bug) | `canon/bug` | The flagged pattern is wrong or insecure whenever it runs. |
| [`risk`](golangci-lint/risk) | `canon/risk` | The pattern works today but hurts under an extra condition. |
| [`design`](golangci-lint/design) | `canon/design` | Breaking the rule changes how code can be tested, built, imported, or reused. |
| [`style`](golangci-lint/style) | `canon/style` | Behavior stays the same. Only readability or consistency changes. |

Findings start with the class in brackets, such as `[bug]`. Each analyzer's
documentation includes a `Class:` line and a `Source:` line.

From a module that includes canon, run
`go doc github.com/temporalio/canon/golangci-lint/bug` to list the bug rules.
Use the other package names to list their rules.

Rule names start with their subject, such as `test_table_driven`,
`goroutine_exit`, or `error_wrap`. Subject prefixes include `test`,
`goroutine`, `lock`, `channel`, `context`, `error`, `time`, `proto`,
`option`, `constructor`, `interface`, `import`, `package`, `log`, `http`,
`comment`, `doc`, `name`, `build`, `panic`, `global`, `struct`, and `func`.
Some rules use more specific subjects, such as `benchmark`, `crypto`, and
`failpoint`.

## Presets

Add a preset to `extends` in `.onelint.yaml`.

```yaml
extends:
  - canon/standard-go
```

| Preset | What it configures |
| --- | --- |
| [`canon/standard-go`](presets/standard-go.yaml) | Go formatting with gci and gofumpt. Selected golangci-lint checks, errortype, workflowcheck, and selected canon style rules. |
| [`canon/standard`](presets/standard.yaml) | Everything in `standard-go`, plus selected canon bug rules, the canon tool adapters, and onelint's gofix and gomodtidy adapters. It offers NilAway as an opt-in. |
| [`canon/strict`](presets/strict.yaml) | Inherits `standard` with the same checks and settings. |

To opt in to NilAway, set `nilaway/.` to `true` under
`linters.golangci-lint.checks`. Set `new-only: true` under
`linters.golangci-lint` to limit findings to changed code.

## Enable or disable analyzers

Under `linters.golangci-lint.checks`, use the class key and list rules by
name under `analyzers`. Set each rule to `true` or `false`. To change a
preset value, name the preset in an override comment. Find its name in
`onelint config`.

```yaml
linters:
  golangci-lint:
    checks:
      canon/style:
        analyzers:
          errorf_wrap_last: false # onelint:override canon/standard-go
```

## Tool adapters

Enable adapters directly under `linters` or `formatters`. Install the
programs they run on `PATH`. Both Buf adapters run `buf`.

- Linters in [`linters/`](linters) report findings from actionlint,
  buf lint, hadolint, and shellcheck.
- Formatters in [`formatters/`](formatters) run buf format,
  buildifier, and shfmt.

```yaml
formatters:
  canon/shfmt: true

linters:
  canon/shellcheck: true
```

## Settings

Put settings under the analyzer's `settings` key. Each setting key is the
name of an analyzer flag. A rule's settings are read when the rule first
runs. onelint passes a YAML list of scalars as a comma-separated flag
value. It encodes mappings and lists containing mappings or lists as JSON.
Use a quoted JSON string for a flag that expects a JSON array of scalars.

```yaml
linters:
  golangci-lint:
    checks:
      canon/design:
        analyzers:
          import_layer_direction:
            settings:
              layers:
                - name: analyze
                  paths: ["golangci-lint/**"]
                - name: shared
                  paths: ["internal/**"]
```

For preset overrides, `exclude`, and `new-only`, see the
[onelint configuration docs](https://github.com/temporalio/onelint#configuration).

## Suppression comments

onelint registers each enabled analyzer as a golangci-lint linter using its
analyzer name. Use `//nolint:errorf_wrap_last` to suppress that rule.
golangci-lint also handles `//nolint` and `//nolint:all`.

A rule that mirrors another check honors that check's directives. For
example, `context_key_type` honors `//nolint:revive`,
`//revive:disable-next-line:context-keys-type`, and
`//lint:ignore SA1029 reason`. Staticcheck also accepts
`//lint:file-ignore` with the check name and a reason. canon drops the
mirrored finding before golangci-lint sees it. Use one linter name for the
finding so `nolintlint` sees a used directive. If only canon reports the
finding, use the canon analyzer name.

## Upgrading from 1.x

Rules were regrouped by class, and some were renamed. Use each rule's
class to choose its `canon/<class>` key under
`linters.golangci-lint.checks` and its Go import path,
`github.com/temporalio/canon/golangci-lint/<class>`. Under `analyzers`,
use the current rule name. Update any `//nolint` comments that name a
renamed rule. See the rename table in the
[release notes](https://github.com/temporalio/canon/releases).

Replace the former `presets/go` entry in `extends` with `canon/standard-go` and
use `# onelint:override canon/standard-go` for overrides of that preset.
Use `canon/standard` for the preset that includes adapters and
`canon/strict` for the preset that inherits it. Adapter keys such as
`canon/shellcheck` and `canon/shfmt` go directly under `linters` and
`formatters`, respectively.

Update the canon pin, then run `onelint config` and `onelint check`.

## Writing for canon

### Add an analyzer

Choose the package by class and add the definition to `definitions()` in
its `analyzers.go`. The definitions build the exported `Analyzers`
slice of `*analysis.Analyzer`.

Set `ID`, `Source`, `Summary`, and `Class` in
[`rule.Info`](internal/rule/rule.go). Use a unique, lowercase, kebab-case
ID that starts with the rule's subject. The analyzer name uses underscores
in place of hyphens. If you set the optional `Family` tag, use the first
word of the analyzer name.

Use a [`syntax.Definition`](internal/syntax/definitions.go) with
`Details` and a `Check` function for a simple rule. Use
`syntax.Configured` for a rule that needs options. If you supply a custom
analyzer through `Build`, use the documentation helpers in
[`internal/syntax`](internal/syntax) to include the class and source in
its `Doc`. Add the analyzer's name and summary to the package comment in
`doc.go`. If it mirrors another check, record the check in `rule.Info.Mirrors`.

### Add tests

Put tests in the class package and fixtures in its `testdata/` directory.
Use [`internal/ruletest`](internal/ruletest) for `// want` fixtures,
catalog checks, and mirrored suppressions. For test suites, put cases in
methods and call `parallelsuite.Run` from the top-level test.

Put cross-package tests in the [`tests/`](tests) module. Update the total
and class counts in [`tests/analyzers_test.go`](tests/analyzers_test.go)
if you add or remove a rule. Run `make verify` to build, vet, and test
both modules.

### Edit adapters and presets

Put the Starlark definition in `linters/<tool>/adapter.star` or
`formatters/<tool>/adapter.star`. Set its phase, declare its options, and
define how it runs and reports findings.
[onelint adapter tutorial](https://github.com/temporalio/onelint/blob/main/docs/adapters.md)

Edit `presets/*.yaml` to change shared configuration. Keep source,
formatter, check, and analyzer keys sorted. Run
`go -C tests test -run '^TestPresets$' .` to check preset definitions
and analyzer names.

Run `make validate` with a development build of onelint to check that
the presets and adapters resolve. Run `make test-adapters` to test
adapters with recorded tool output.

### Survey analyzers

The [rule survey harness](internal/rulesurvey) runs all canon Go analyzers
with their default settings. Pass the path to a Git checkout and an output
directory outside this repository.

```sh
go run ./internal/rulesurvey/cmd/rulesurvey run -root /path/to/checkout -label sample -out /path/to/output
go run ./internal/rulesurvey/cmd/rulesurvey aggregate -out /path/to/output
```

Use `-modules` to survey multiple Go modules and `-tags` or `-module-tags`
to set build tags. Each run writes `findings.jsonl`, `errors.jsonl`, and
`run.json` under its label. Aggregation writes `summary.csv`, `zero.txt`,
and `cofiring.csv` for per-rule counts and rates, rules with zero findings,
and pairs of rules that report the same line.

### Release

Run the [Release workflow](.github/workflows/release.yml) from the
default branch with the Go module version to publish. It checks that
`go.mod` is tidy, runs `make test` and `go vet ./...`, and creates the
tag and GitHub release. Include the analyzer rename table in the release
notes.
