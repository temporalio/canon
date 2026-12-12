// Package rule holds what the rule packages share: rule metadata,
// the checks of other linters a rule mirrors, analyzer names, import paths
// relative to a module, and path globs.
package rule

import (
	"slices"
	"strings"
)

// Class describes the consequence of breaking a rule.
type Class string

const (
	Bug    Class = "bug"
	Risk   Class = "risk"
	Design Class = "design"
	Style  Class = "style"
)

// Valid reports whether c is a rule class.
func (c Class) Valid() bool {
	switch c {
	case Bug, Risk, Design, Style:
		return true
	}
	return false
}

// Info describes one rule.
type Info struct {
	// ID is the rule's kebab-case identifier.
	ID string
	// Source names the document or person the rule comes from.
	Source string
	// Class describes the consequence of breaking the rule.
	Class Class
	// Family is an optional subject tag that matches the first word of the analyzer name.
	Family string
	// Summary states the rule in one line.
	Summary string
	// Mirrors lists the checks of other linters that the rule reimplements,
	// whose suppression comments suppress the rule too.
	Mirrors []Mirror
}

// Revive is revive's name in golangci-lint. Its own directives are
// //revive:disable and //revive:enable.
const Revive = "revive"

// Staticcheck is staticcheck's name in golangci-lint. Its own directives
// are //lint:ignore and //lint:file-ignore.
const Staticcheck = "staticcheck"

// Mirror names a check of another linter that a rule reimplements. The
// suppression comments written for that check suppress the rule too, so a
// codebase's existing, deliberate suppressions keep meaning what they mean.
type Mirror struct {
	// Linter is the linter's name in golangci-lint, such as "revive" or
	// "errorlint".
	Linter string
	// Check names the check within the linter the way the linter's own
	// directives name it, such as "deep-exit" or "unchecked-type-assertion". It
	// is empty when the linter is a single check.
	Check string
}

// Mirroring returns the rule with the mirrored checks added.
func (r Info) Mirroring(mirrors ...Mirror) Info {
	r.Mirrors = append(slices.Clip(r.Mirrors), mirrors...)
	return r
}

// Whole names a linter that is a single check.
func Whole(linter string) Mirror {
	return Mirror{Linter: linter}
}

// Check names a check of a linter.
func Check(linter, check string) Mirror {
	return Mirror{Linter: linter, Check: check}
}

// AnalyzerName converts a rule ID into the name of the analyzer that
// implements it. Analyzer names must be identifiers, so hyphens become
// underscores.
func AnalyzerName(ruleID string) string {
	return strings.ReplaceAll(ruleID, "-", "_")
}

// ImportPath is a package's import path.
type ImportPath string

// Within returns the import path relative to the module path. A package
// outside the module keeps its full path, and the module's root package is
// ".".
func (p ImportPath) Within(modulePath string) string {
	if modulePath == "" {
		return string(p)
	}
	if string(p) == modulePath {
		return "."
	}
	return strings.TrimPrefix(string(p), modulePath+"/")
}
