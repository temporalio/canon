# ❖ lintx

lintx provides Go analyzers that complement the standard lint suite. It also
provides tool adapters for [onelint](https://github.com/temporalio/onelint).

## Using lintx

### Install and pin

Install onelint 0.31 or later and run `onelint init` in your repository.
Keep the `version` it writes to `.onelint.yaml`. Add lintx as a source and
replace `<version>` in the example with the lintx release you want.

```sh
go install github.com/temporalio/onelint@latest
onelint init
```

### Presets

Pick one preset in `extends`.

```yaml
sources:
  lintx: github.com/temporalio/lintx@<version>
extends:
  - lintx/standard
```

- `lintx/standard` is a good starting point for existing Go projects at Temporal.
- `lintx/standard-go` enables the Go checks shared by the presets.
- `lintx/strict` adds more opinionated rules on top of `standard`.

`standard` also offers NilAway, which stays off until you choose it. To enable
it, name its module in your `.onelint.yaml`:

```yaml
linters:
  golangci-lint:
    checks:
      go.uber.org/nilaway: true
```

On an existing codebase, pair it with onelint's `new-only` setting.

Run `onelint config` to see the resolved configuration and the names of the
presets that set each value. Run `onelint check` to lint your repository.

### Topics and classes

Rules are grouped by topic. Each topic uses the configuration key `lintx/<topic>`.

| Topic | Configuration key | Go package directory |
| --- | --- | --- |
| APIs | `lintx/api` | `golangci-lint/api/` |
| Builds | `lintx/build` | `golangci-lint/build/` |
| Concurrency | `lintx/concurrency` | `golangci-lint/concurrency/` |
| Context | `lintx/context` | `golangci-lint/context/` |
| Documentation | `lintx/docs` | `golangci-lint/docs/` |
| Errors | `lintx/errors` | `golangci-lint/errors/` |
| HTTP | `lintx/http` | `golangci-lint/http/` |
| Go idioms | `lintx/idioms` | `golangci-lint/idioms/` |
| Package layering | `lintx/layering` | `golangci-lint/layering/` |
| Logging | `lintx/logging` | `golangci-lint/logging/` |
| Naming | `lintx/naming` | `golangci-lint/naming/` |
| Options | `lintx/options` | `golangci-lint/options/` |
| Program behavior | `lintx/program` | `golangci-lint/program/` |
| Protocol Buffers | `lintx/proto` | `golangci-lint/proto/` |
| Security | `lintx/security` | `golangci-lint/security/` |
| Testing | `lintx/testing` | `golangci-lint/testing/` |
| Time | `lintx/time` | `golangci-lint/time/` |

Each rule has a class. Findings start with the class in brackets, such as
`[risk]`.

- `bug` means the flagged pattern is wrong or insecure whenever it runs.
- `risk` means the flagged pattern works today but hurts under an extra condition.
- `design` means breaking the rule changes how code can be tested, built, imported or reused.
- `style` means the behavior stays the same and only readability or consistency changes.

### Enable analyzers

Run `go doc github.com/temporalio/lintx/golangci-lint/errors` to list that topic's
rules and summaries. Substitute the topic you want to inspect. Rules
reflect their sources and can disagree. Enable the ones that fit your project.

Use `alias/topic` under `linters.golangci-lint.checks`. Set each analyzer
you want to run to `true` under `analyzers`. This example uses the `lintx`
source declared above.

```yaml
linters:
  golangci-lint:
    checks:
      lintx/errors:
        analyzers:
          errorf_wrap_last: true
      lintx/idioms:
        analyzers:
          signature_layout: true
      lintx/layering:
        analyzers:
          dircycles: true
      lintx/testing:
        analyzers:
          specificerror: true
```

### Settings

Put an analyzer's settings under its `settings` key. The keys are analyzer
flags. Rules using lintx's settings helper read their flags when they first
run. A list of scalars becomes a comma-separated flag value. Maps and lists
containing maps or lists are encoded as JSON. If a flag needs a JSON array
of scalars, use a quoted JSON string.

```yaml
linters:
  golangci-lint:
    checks:
      lintx/layering:
        analyzers:
          layer_direction:
            settings:
              layers:
                - name: app
                  paths: ["app/**"]
```

See the onelint documentation for preset overrides, `exclude`, and the
`new-only` ratchet. [onelint configuration](https://github.com/temporalio/onelint#configuration)

### Suppression comments

onelint registers each enabled analyzer as a separate golangci-lint linter
using its name. Use `//nolint:errorf_wrap_last` to silence that rule.
golangci-lint handles blanket suppressions such as `//nolint` and
`//nolint:all`.

A rule that mirrors another linter's check also honors that check's
suppression comments. For example, a mirrored finding may be suppressed by
`//nolint:revive`, `//revive:disable-next-line`, or `//lint:ignore SA1029`
followed by a reason where the directive requires one. The analyzer drops
the finding before golangci-lint sees it. Name one linter in the directive
for that finding. If you name both, `nolintlint` can flag the lintx name as
unused. If the other linter reports nothing on that line, name the lintx rule.

### Tool adapters

Enable adapters directly under `formatters` or `linters`. Install the tools
they run on `PATH`.

An adapter runs on the onelint host, so a lintx release needs the onelint
version named in its release notes.

```yaml
formatters:
  lintx/shfmt: true

linters:
  lintx/shellcheck: true
```

### Upgrade lintx

Read the release notes and apply any listed configuration changes. Update the
lintx pin in `.onelint.yaml`, then run `onelint config` and `onelint check`.
[lintx releases](https://github.com/temporalio/lintx/releases)

## Writing for lintx

### Package layout

Put analyzer code in `golangci-lint/<topic>/`. Users enable each rule
separately. Preset YAML lives in `presets/`. Each tool adapter has its own
directory under `linters/` or `formatters/`, according to its phase.

### Add an analyzer

Each topic package exports `var Analyzers []*analysis.Analyzer` with one
entry per rule. Set the rule's class, family and source in its metadata.
Use the topic package name as the family.

Add each rule's name and summary to the package comment in `doc.go` so
`go doc` lists the rules. Use the analyzer's `Doc` field to explain what
it flags and cite the rule's source. Rule IDs use hyphens where the analyzer
names use underscores. Choose a lowercase analyzer name that differs from
other analyzer, linter, and formatter names. Avoid names that start with
`all`.

Use `internal/rule` for rule metadata and name conversion and
`internal/syntax` for shared Go analysis helpers. Use `internal/setting`
for analyzer flag values and `internal/mirrors` for suppression comments
from checks a rule mirrors.

### Add tests

Put package-specific tests in the package they exercise and fixture code under
its `testdata/` directory. Use `internal/ruletest` to run rules against fixtures
with `// want` comments and check rule documentation and suppressions.

Put test cases in methods on a suite from `go.temporal.io/testx/parallelsuite`.
Call `parallelsuite.Run` from each top-level `Test` function.

Put cross-package analyzer and preset tests in the `tests/` module. Its
separate `go.mod` keeps upstream analyzers and the YAML parser used by these
tests out of the root module's dependency graph. `make test` runs both modules.

The tests scan the root module for packages that export analyzers, then run a
generated program to enumerate their analyzers. Update `expectedAnalyzerCount`
in `tests/analyzers_test.go` when you add or remove a rule.

### Edit adapters and presets

Put a tool's Starlark definition in `linters/<tool>/adapter.star` or
`formatters/<tool>/adapter.star`.
Set its phase, declare its options, and define how it runs and reports
findings. [onelint adapter tutorial](https://github.com/temporalio/onelint/blob/main/docs/adapters.md)

Edit `presets/*.yaml` to change the shared configuration. Keep source,
formatter, check, and analyzer keys sorted. Run
`go -C tests test -run '^TestPresets$' .` to validate preset definitions and
enabled analyzer names.

Run `make validate` with a development build of onelint to check that every
preset and adapter loads. The command prints the resolved source names and
adapter phases. It does not build analyzers.

Run `make test-adapters` to run each adapter's golden cases in its `testdata/`
directory with `onelint adapter test`. The cases feed recorded tool output to
the adapter, so they need no installed tools.

### Release

Use a `v1.N.0` tag for a minor release. Run the Release workflow from the
default branch with the version you want to publish. It verifies the module,
runs `make test` and `go vet ./...`, and then creates the tag and GitHub
release.

Document migrations in the release notes when users need to change their
configuration, such as after an analyzer rename or a preset change.
