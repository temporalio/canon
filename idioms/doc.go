// Package idioms holds analyzers for Go language idioms.
//
// The nesting_weighted_length rule holds every function to a budget of lines
// weighted by how deeply each is nested. The check follows moshez/stolid,
// a Python linter.
//
// Analyzers
//
//   - defer_in_loop: no defer inside a loop body.
//   - empty_slice_literal: declare empty slices as var s []T, not s := []T{}
//   - float_equality: no floating-point equality comparisons.
//   - format_quote_verb: use %q for strings that need quoting
//   - indent_error_flow: handle the error first and return; the normal path continues unindented
//   - init_only_for_setup: use init only for initialization that declarations cannot express
//   - line_of_sight: line of sight: the happy path stays at the left margin
//   - mutable_globals: no mutable package-level variables
//   - nesting_weighted_length: every function fits a weighted-line budget in which nested lines cost more
//   - no_goto: no goto
//   - parsedbounds: guard fixed indexes into parsed input with a length check
//   - repeated_strings: no string literal repeated three or more times in a package
//   - return_early: return early: guard clauses, not nested ifs
//   - signature_layout: a split signature has every parameter on one line or one parameter per line
package idioms
