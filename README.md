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

`canon/default-go`, `canon/default`, and `canon/strict` require onelint 0.42
or later. `canon/functional-core` requires 0.40 or later. Add a preset to
`extends` in `.onelint.yaml`.

```yaml
extends:
  - canon/default
```

| Preset | When to use it |
| --- | --- |
| [`canon/default`](presets/default.yaml) | Formatting, a baseline of linters and Go analyzers, selected canon rules, and the tool adapters. It enables golangci-lint's `nolintlint` to require an explanation on every `//nolint` directive. |
| [`canon/functional-core`](presets/functional-core.yaml) | Projects that keep domain logic in a functional core and side effects in an imperative shell. |
| [`canon/strict`](presets/strict.yaml) | Projects that want a tighter bar for Go file layout, test tables and the reasons given for suppressions. |

In `canon/strict`, a Go file reads from the top down. It opens with its constants and
variables, each in a single block, followed by the type the file is named after: first its
constructors, then its methods. A function that serves only one declaration sits directly
below it, so code appears in the order a reader needs it. Other types follow in the same
shape, then the exported functions, and the helpers that several declarations share close
the file. Since each type with methods has a file of its own, you can find any type, and
everything that belongs to it, by its name.

### File layout

| Rule | What it checks |
| --- | --- |
| `file_name_catch_all` | Name files after their concern. If a catch-all type requires the filename, rename the type. |
| `file_order` | Put values first, then type blocks, entry points and exported functions, and shared helpers. A sole-caller helper follows its caller. |
| `file_place_helper` | Keep a helper in the one other file that uses it. A declaration whose values share a named package type stays with that type. |
| `file_place_method` | Keep methods in the file that declares their receiver type or in a build-constrained sibling. |
| `file_place_type` | Declare one type with methods per production file and name the file after it, allowing build suffixes. |

### Functional core, imperative shell

The core is a set of functions that turn facts into decisions and effects.
The shell reads from databases and services, passes the facts into the core
as values, and performs the effects the core returns. If an effect produces
new facts, the shell passes them into the next core function call. Add
`canon/functional-core` to `extends` alongside any other presets you use.

The preset checks production packages under `internal/domain`, including
paths such as `orders/internal/domain/pricing`. It flags imports of
same-module packages outside the core and uses depguard to block common
I/O packages and client SDKs. It also flags calls that use the system clock,
host time zone, process environment, global random generators, filesystem,
or standard I/O. Reading `time.Local` or `crypto/rand.Reader` also counts
as an ambient effect. Pass the current time in as a value, for example.
An injected pure function, such as a clock function that returns a fixed
time, is also fine.

The preset enables `core_no_context` and `core_no_concurrency`. The shell
handles cancellation and concurrency. The rules flag uses of `context`,
goroutines, channels, `select`, and synchronization. The `sync.Once`
family is allowed for memoizing pure values.

By default, `core_no_context` flags all explicit uses of the `context`
package. If an existing API needs to keep its context parameter, set
`allow-context-parameters` to `true`. A context in a signature advertises
cancellation that a pure function never honors, so use this setting as
an escape hatch.

With the setting on, signatures may include `context.Context` in
parameters and results, including in interface methods and function
types. A function can leave its context parameter unused or pass it
directly to a function or method declared in a package matching
`core-dirs`. Calls through interfaces declared in the core also count.
A function may return the context result of a core call directly.
A function literal may capture a context if its body consists of a
single core call, either as a statement or as the sole return expression.
Calls into the `context` package, context method calls, storage, direct
returns of a context variable, and passing a context outside the core
still produce findings.

```yaml
linters:
  golangci-lint:
    checks:
      canon/design:
        analyzers:
          core_no_context:
            settings:
              allow-context-parameters: true
```

Seal `Event` and `Effect` with an unexported marker method and annotate
each interface with `//sumtype:decl`.

```go
//sumtype:decl
type Event interface{ isEvent() }

type OrderPlaced struct{ ID string }

func (OrderPlaced) isEvent() {}

//sumtype:decl
type Effect interface{ isEffect() }

type SendReceipt struct{ OrderID string }

func (SendReceipt) isEffect() {}
```

For example, a core function might have called an injected mailer directly.

```go
func HandleOrderPlaced(ctx context.Context, mailer ReceiptMailer, event OrderPlaced) error {
	return mailer.SendReceipt(ctx, event.ID)
}
```

Move the mailer into the shell. The core receives the order event and
returns a `SendReceipt` effect.

```go
func Handle(event Event) []Effect {
	switch event := event.(type) {
	case OrderPlaced:
		return []Effect{SendReceipt{OrderID: event.ID}}
	}
	return nil
}
```

The shell passes in the event and uses its context when it sends the receipt.

```go
for _, effect := range domain.Handle(event) {
	switch effect := effect.(type) {
	case domain.SendReceipt:
		if err := mailer.SendReceipt(ctx, effect.OrderID); err != nil {
			return err
		}
	}
}
```

The preset enables `gochecksumtype` to check type switches over these
interfaces. List each variant in its own case or in a case that handles
multiple variants. A `default` branch leaves unlisted variants uncovered.

Under `linters.golangci-lint.checks.canon/design.analyzers.core_imports.settings`,
set `core-dirs` to change the path segments that identify the core and
`core-allowed-imports` to allow specific module-relative package prefixes
and their subpackages. The allow list starts empty.

To move the core to `component/logic`, set `core-dirs` on
all three analyzers and replace the inherited depguard `files` list.
The `# onelint:replace` comment removes the `internal/domain` globs, and
the last entry keeps test files out of the depguard rule.

```yaml
linters:
  golangci-lint:
    checks:
      canon/design:
        analyzers:
          core_imports:
            settings:
              core-dirs: [component/logic]
          core_no_concurrency:
            settings:
              core-dirs: [component/logic]
          core_no_context:
            settings:
              core-dirs: [component/logic]
      depguard:
        settings:
          rules:
            functional-core:
              files: # onelint:replace
                - '${base-path}/component/logic/**'
                - '${base-path}/**/component/logic/**'
                - '!**/*_test.go'
```

For a local exception, use `//nolint:core_imports` or `//nolint:depguard`
with a reason. Keep shared domain code in the core. A separate kit tier
would add a dependency boundary that each project would have to define.

#### Upgrading

If your core declares I/O ports or takes a context, move the port and
context into the shell. Have the shell pass the data the core needs as
values. Return an effect when the shell needs to do more work.

If you need to keep either pattern during migration, set the corresponding
rule to `false` in `.onelint.yaml` and leave a comment explaining why.

```yaml
linters:
  golangci-lint:
    checks:
      canon/design:
        analyzers:
          # The order core still coordinates concurrent receipt delivery.
          core_no_concurrency: false # onelint:override
          # The order core still passes a context to its receipt mailer.
          core_no_context: false # onelint:override
```

## Go analyzers

The analyzers run through golangci-lint. Configure them under
`linters.golangci-lint.checks`.

- `failpointlint` checks failpoint declarations, registry nil guards, and
  arguments to test-only failpoints. `canon/default-go` enables it.
- `parallelsuitelint` checks that tests use the parallelsuite runner.
  `canon/default-go` offers it only when a selected Go module requires
  `go.temporal.io/testx`, directly or indirectly. Answer the offer in
  `.onelint.yaml` as shown below.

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

### Enum conversions

Enable `enum_owned_conversion` under `canon/design` to have each package
validate the enum values it owns. For example, parse a string with
`status.ParseKind` before using it as a `status.Kind`. If the package has no
exported function returning `(Kind, error)` or `(Kind, bool)`, add one.

The rule treats a named type as an enum when a package-level `const`
declaration defines at least two constants of that type or defines a constant
of that type using `iota`. It checks conversions between packages of the same
module, including in tests. You can convert a constant or a value that
already has the enum type. Types declared in generated files are exempt.

### Opt-in offers

Onelint 0.42 requires an answer in `.onelint.yaml` when a preset offer
applies. Run `onelint config` to see pending offers. Add an answer under
the indicated key. An opt-in answer needs no override comment.
See [Opt-in offers in the onelint README](https://github.com/temporalio/onelint#opt-in-offers).

| Add under | Enable | Decline |
| --- | --- | --- |
| `linters.golangci-lint.checks` | `parallelsuitelint/.: {analyzers: {parallelsuitelint: true}}` | `parallelsuitelint/.: {analyzers: {parallelsuitelint: false}}` |
| `linters.golangci-lint.checks` | `nilaway/.: true` | `nilaway/.: false` |
| `formatters` | `canon/yamlfmt: true` | `canon/yamlfmt: false` |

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

For `enum_owned_conversion`, `enum-definition` defaults to `narrow`. Set
it to `wide` to count a named type with even one package-level constant
of that type in its declaring package. This setting is temporary while
the two definitions are surveyed.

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

If callers can supply any value of a type, put `//canon:open-enum` on its
own line in the type's doc comment. For a grouped `type` declaration, put
the directive on the individual type's doc comment. The directive exempts
the type from `enum_owned_conversion` in all callers.

```go
// Label holds a caller-defined label.
//
//canon:open-enum
type Label string
```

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

Before a release, run onelint's compatibility check to verify that the
presets and adapters resolve and that the analyzer packages export
`Analyzer` or `Analyzers`. Run `mise run validate` to run the same check
locally with onelint on `PATH`. Use a development build of onelint or the
version pinned in `.onelint.validation.yml`. Run `mise run test-adapters`
to test adapters with recorded tool output.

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

Use `commits` to measure how often a rule reports on lines that a commit
adds. On a branch that uses squash merges, each commit is one pull request.

```sh
go run ./internal/rulesurvey/cmd/rulesurvey commits -root /path/to/checkout -label sample -out /path/to/output -ref main -n 100
go run ./internal/rulesurvey/cmd/rulesurvey aggregate-commits -out /path/to/output
```

It takes the latest `-n` commits (default 100) that change handwritten Go
files, analyzes only the packages they touch, and keeps the findings on
added lines. It writes one record per commit to `<out>/<label>/commits.jsonl`
and resumes where it stopped. `aggregate-commits` writes
`commits-summary.csv` and `commits-summary-by-repo.csv`, with each rule's
hit rate and its findings per hit.

Analyzing only changed packages hides some of what rules that look across
packages, such as the import rules, would report on a whole module.

### Release

Run the [Release workflow](.github/workflows/release.yml) from the
default branch with the Go module version to publish. It checks that
`go.mod` is tidy, runs `mise run test` and `go vet ./...`, and creates the
tag and GitHub release. Include the analyzer rename table in the release
notes.
