// Package mirrors honours the suppression comments of other linters for the
// rules that reimplement their checks, reading each comment as
// golangci-lint, Staticcheck and revive do.
//
// golangci-lint matches //nolint by linter name, so a comment written for
// revive does not reach an analyzer of this module. A rule whose rule.Info
// lists the checks it mirrors gets its analyzer wrapped by [honour]: a
// finding is dropped when a named //nolint, //lint:ignore,
// //lint:file-ignore or //revive:disable directive covers it and silences a
// check the rule mirrors.
//
// The finding is dropped inside the analyzer, before golangci-lint sees it,
// and the analyzer cannot know which linters golangci-lint runs. So with
// nolintlint on, a comment naming both the other linter and the canon
// entry, as //nolint:revive,kennedy, is reported as unused for the entry,
// and a comment naming only the other linter is reported as unused where
// that linter does not fire. Name only one of them; where the other linter
// reports nothing on the line, name the canon entry.
package mirrors
