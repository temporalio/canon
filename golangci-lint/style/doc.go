// Package style holds analyzers for readability and consistency in Go code.
//
// Analyzers
//
//   - actionable_logs: log only actionable information
//   - channel_direction: channel parameters are directional when the function only sends or only receives
//   - comment_why_not_what: comments explain why, not what
//   - consider_format: a CONSIDER reads CONSIDER(<name>): <description>
//   - consistent_parameter_names: don't change a variable's name between functions for the same concept
//   - constructor_name: a constructor of type T is named NewT, or New for the package's own type
//   - doc_comment_sentence: doc comments are full sentences that begin with the name being documented
//   - doc_go: every package has a doc.go explaining its concepts and terminology
//   - duplicated_test_helpers: test helpers duplicated across a package's test files become a method on the relevant type
//   - empty_slice_literal: declare empty slices as var s []T, not s := []T{}
//   - error_log_opt_out_comment: a test logger option that tolerates error logs needs a comment naming the expected log
//   - errorf_wrap_last: put %w at the end: "...: %w"
//   - failpoint_key_enum: failpoint keys are constants of the failpoint key enum
//   - format_quote_verb: use %q for strings that need quoting
//   - generic_package_name: a package is named for what it provides, never with a generic word
//   - got_before_want: in a failure message, got comes before want
//   - handle_errors_once: handle an error once: either log it or return it, never both
//   - indent_error_flow: handle the error first and return; the normal path continues unindented
//   - init_only_for_setup: use init only for initialization that declarations cannot express
//   - json_helpers: JSON is encoded and decoded through shared generic helpers, not inline in each handler
//   - line_of_sight: line of sight: the happy path stays at the left margin
//   - locked_suffix_earned: a function with the Locked or RLocked suffix touches fields inside mu
//   - log_key_style: log keys use one naming style.
//   - marker_comments: no XXX, HACK or BUG markers in comments
//   - middleware_shape: middleware is func(http.Handler) http.Handler; its dependencies go to an outer function that returns it
//   - mutex_embedded_in_mu: a struct's mutex is embedded, unnamed, in a field named mu of anonymous struct type
//   - name_not_comment: a better name for a variable is hiding in its comment
//   - named_results: named results only where they document something
//   - nesting_weighted_length: every function fits a weighted-line budget in which nested lines cost more
//   - no_get_prefix: getters are named X, not GetX
//   - no_goto: no goto
//   - no_named_mutex: no named mutex fields
//   - no_self_wait: if a function waits on its own goroutine, do the work directly
//   - no_test_frameworks: don't use testing frameworks or DSLs; use the standard testing package
//   - no_type_in_name: don't name variables after their types
//   - options_field_doc: every Options field has a doc comment
//   - options_file: the Options struct lives in {component}_options.go
//   - options_pointer_tristate: a pointer field in Options is only for a genuine three-state value
//   - options_struct_name: the Options struct is named {Component}Options
//   - pointer_to_small_value: don't pass pointers to small values to save bytes
//   - proto_convert_location: proto-to-POGO conversion functions live in <component>/v1/convert.go
//   - repeated_strings: no string literal repeated three or more times in a package
//   - return_early: return early: guard clauses, not nested ifs
//   - rewrite_not_apologize: don't comment bad code; rewrite it
//   - routes_file: all routes are registered in one routes.go file
//   - signature_layout: a split signature has every parameter on one line or one parameter per line
//   - test_compare_cmp: compare structs with cmp.Diff and protos with protocmp, not hand-written field checks
//   - test_failure_message: test failures say what was wrong
//   - test_logger: tests use the test logger, never a no-op or standard logger
//   - test_table_driven: prefer table-driven tests for many inputs to the same logic
//   - testify_assertions_only: assertions use testify/require and testify/assert only
//   - todo_format: a TODO reads TODO(<name>): <ticket URL>, with commentary indented on the lines after it
//   - unexported_default: unexported is the default; export only what other packages use
//   - unguarded_fields_outside_mu: unguarded, immutable fields are outside mu
//   - unused_interface: don't define an interface before a second implementation or a consumer needs it
//   - variadic_parameters: prefer variadic ...T over []T parameters when callers usually pass a few items
//   - wrap_errors: wrap errors with context when returning them up a layer
package style
