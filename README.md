# § canon

[![Release](https://img.shields.io/github/v/release/temporalio/canon)](https://github.com/temporalio/canon/releases)

Go analyzers, tool adapters and presets for [onelint](https://github.com/temporalio/onelint).

## Install

Use onelint 0.35 or later. Run `onelint init` in your Git repository and
keep the `version` it writes to `.onelint.yaml`. Pin canon under
`sources` with its release tag, including the leading `v`, and its module
hash. If the hash is missing, onelint prints the line to paste.

This example enables `test_specific_error`, which checks tests that
assert only the presence of an error.

```yaml
version: 0.35.0

sources:
  canon: github.com/temporalio/canon@<version>#<hash>

targets:
  default:
    languages:
      go:
        golangci-lint: 2.14.0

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

## Presets

Add a preset to `extends` in `.onelint.yaml`.

```yaml
extends:
  - canon/default
```

| Preset | When to use it |
| --- | --- |
| [`canon/default`](presets/default.yaml) | Formatting, a baseline of linters and Go analyzers, selected canon rules, and the tool adapters. It enables golangci-lint's `nolintlint` to require an explanation on every `//nolint` directive. |
| [`canon/strict`](presets/strict.yaml) | Projects with a lot of AI-generated code, or any project that wants a tighter bar. It adds `map_keys_sorted`, `file_place_helper`, `file_place_method`, `file_place_type`, `file_name_catch_all`, `type_members_contiguous`, `func_helper_follows_caller`, and golangci-lint's `decorder` and `grouper` to `default`. It also enables `test_table_inline`, which puts test cases used by a single range loop in that loop's range clause, and `nolint_reason`, which checks why a suppression is safe. |

## Go analyzers

The analyzers run through golangci-lint. Configure them under
`linters.golangci-lint.checks`.

### Classes

The four Go analyzer packages live under `linters/golangci-lint/`. Class
describes the consequence of breaking a rule.

| Package | onelint key | Class |
| --- | --- | --- |
| [`bug`](linters/golangci-lint/bug) | `canon/bug` | The flagged pattern is wrong or insecure whenever it runs. |
| [`risk`](linters/golangci-lint/risk) | `canon/risk` | The pattern works today but hurts under an extra condition. |
| [`design`](linters/golangci-lint/design) | `canon/design` | Breaking the rule changes how code can be tested, built, imported, or reused. |
| [`style`](linters/golangci-lint/style) | `canon/style` | Behavior stays the same. Only readability or consistency changes. |

Findings start with canon and the class in brackets, such as `[canon/bug]`. Each analyzer's
documentation includes a `Class:` line and a `Source:` line.

From a module that includes canon, run
`go doc github.com/temporalio/canon/linters/golangci-lint/bug` to list the bug rules.
Use the other package names to list their rules.

Rule names start with their subject, such as `test_table_driven`,
`goroutine_exit`, or `error_wrap`.

### Enable or disable

Under `linters.golangci-lint.checks`, use the class key and list rules by
name under `analyzers`. Set each rule to `true` or `false`. To change a
preset value, name the preset in an override comment. Find its name in
`onelint config`.

```yaml
linters:
  golangci-lint:
    checks:
      canon/bug:
        analyzers:
          time_domain_mixing: false # onelint:override canon/default
```

### Settings

Put settings under the analyzer's `settings` key, named after the
analyzer's flags.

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
                  paths: ["linters/golangci-lint/**"]
                - name: shared
                  paths: ["internal/**"]
```

For preset overrides, `exclude`, and `new-only`, see the
[onelint configuration docs](https://github.com/temporalio/onelint#configuration).

### Suppression comments

Suppress a rule with `//nolint:<rule>`, as for any golangci-lint linter. A rule
that mirrors another linter's check also honors that linter's directives, so
existing suppressions keep working.

Give the reason after a second `//`, as in
`//nolint:errcheck // rows are closed by the caller`. The `nolintlint` check
in `canon/default` reports missing explanations. In `canon/strict`,
`nolint_reason` requires at least three words that explain why the suppression
is safe. Reasons that start with “existing usage” or “legacy” need a concrete
explanation. To defer the work to a tracked issue, use `TODO(name): https://...`.

## Other tools

Enable adapters directly under `linters` or `formatters`. Install the
programs they run on `PATH`.

- Linters in [`linters/`](linters) report findings from tools such as
  actionlint and shellcheck.
- Formatters in [`formatters/`](formatters) run tools such as shfmt, yamlfmt and
  buildifier.

```yaml
formatters:
  canon/shfmt: true

linters:
  canon/shellcheck: true
```

## Contributing

### Add an analyzer

Choose the package by class under `linters/golangci-lint/` and add the
definition to `definitions()` in its `analyzers.go`. The definitions build
the exported `Analyzers` slice of `*analysis.Analyzer`.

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
if you add or remove a rule. Run `mise run verify` to build, vet, and test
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

Run `mise run validate` with a development build of onelint to check that
the presets and adapters resolve. Run `mise run test-adapters` to test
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

#### Survey new findings by commit

Use `commits` to measure how often a rule reports on lines introduced
by a commit. On a branch that uses squash merges, each selected commit
represents one pull request.

```sh
go run ./internal/rulesurvey/cmd/rulesurvey commits -root /path/to/checkout -label sample -out /path/to/output -ref main -n 100
go run ./internal/rulesurvey/cmd/rulesurvey aggregate-commits -out /path/to/output
```

The survey walks the first-parent history of `-ref` (default `HEAD`),
newest first. It skips merges and reports how many commits it passed
over because they changed no handwritten Go files. It selects up to
`-n` commits (default 100). A handwritten Go file has a `.go` suffix,
lives outside `vendor` and `testdata`, and has no leading
`// Code generated ... DO NOT EDIT.` marker. Deletions use the file
from the parent. The initial commit is compared with an empty tree.

The survey checks out each commit in a shared scratch clone at `-work`
(default `<out>/<label>/work`). Put the clone and output outside the
source checkout. The survey reuses the scratch clone and leaves the
source checkout untouched. The `-modules`, `-tags`, `-module-tags`, and
`-redact` flags work as they do with `run`. Each selected module uses
the directories with handwritten Go changes and Go source remaining
at that commit. Each package is analyzed with its full source. A
finding counts when its reported line is in a zero-context diff hunk
on the new side of a handwritten Go file.

The survey appends one record per commit to `<out>/<label>/commits.jsonl`.
Each record has the commit and parent hashes, the committer date,
the number of handwritten Go files changed and Go lines added across
the checkout, the number of analyzed package variants, and the findings
and errors. Findings include the rule, repository-relative file, line,
and message. A commit that times out or fails can have partial results.
The default time limits are 3 hours for the run and 10 minutes per commit.
Rerunning with the same output and label skips hashes already recorded,
including those with errors.

`aggregate-commits` writes `commits-summary.csv` across all labels and
`commits-summary-by-repo.csv` for each label, with the label in `repo`.
Both include every known rule, including rules with zero findings.

| Column | Definition |
| --- | --- |
| `commits_total` | Number of selected commits recorded, including commits with errors. |
| `commits_hit` | Number of those commits with at least one finding of the rule. |
| `hit_rate` | `commits_hit / commits_total`, or 0 when the total is zero. |
| `findings_total` | Sum of the rule's findings over all recorded commits. |
| `median_per_hit`, `p90_per_hit` | The 50th and 90th nearest-rank percentiles of the per-commit counts among hits. Sort the counts and take the entry at rank ceil(percentile × hits / 100), starting at rank 1. Both are 0 when there are no hits. |
| `max_per_hit` | Largest per-commit count among hits, or 0 when there are no hits. |
| `findings_per_1000_added_lines` | 1,000 times `findings_total` divided by the sum of `added_go_lines` across all recorded commits, or 0 when that sum is zero. |

Limiting analysis to changed packages can reduce what rules that reason
across packages see or report compared with a whole-module survey. A
change can also cause a finding on an existing line or in an unchanged
package. Neither contributes to the added-line counts.

| Rules | What the analyzer sees |
| --- | --- |
| `import_directory_cycles` | Builds a module-wide import inventory with `go list`. It reports cycle edges in the packages analyzed, so edges in unchanged packages are outside the survey. |
| `import_boundary`, `import_component_cycles`, `import_layer_direction`, `import_same_layer`, `import_root_stdlib`, `import_types_minimal`, `log_foundation` | Check import paths in the current package. The checks still have those paths, but run on fewer importers. |
| `format_quote_verb` | Imports object facts about text builders. The analysis driver still computes facts in imported dependencies of a changed package. |
| `error_typed_nil` | Can inspect the source of imported allocation helpers when classifying a return value. |
| `slice_parsed_bounds` | Requires SSA from `buildssa` for the current package. That prerequisite is available for changed packages. |

### Release

Run the [Release workflow](.github/workflows/release.yml) from the
default branch with the Go module version to publish. It checks that
`go.mod` is tidy, runs `mise run test` and `go vet ./...`, and creates the
tag and GitHub release. Include the analyzer rename table in the release
notes.
