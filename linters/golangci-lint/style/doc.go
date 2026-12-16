// Package style holds analyzers for readability and consistency in Go code.
//
// The nolintlint check in canon/default reports missing explanations.
//
// Analyzers
//
//   - channel_direction: channel parameters are directional when the function only sends or only receives
//   - comment_consider_format: a CONSIDER reads CONSIDER(<name>): <description>
//   - comment_markers: no XXX, HACK or BUG markers in comments
//   - comment_rewrite: don't comment bad code; rewrite it
//   - comment_todo_format: a TODO reads TODO(<name>): <ticket URL>, with commentary indented on the lines after it
//   - comment_why_not_what: comments explain why, not what
//   - constructor_name: a constructor of type T is named NewT, or New for the package's own type
//   - doc_comment_sentence: doc comments are full sentences that begin with the name being documented
//   - doc_go: every package has a doc.go explaining its concepts and terminology
//   - error_flow_indent: handle the error first and return; the normal path continues unindented
//   - error_handle_once: handle an error once: either log it or return it, never both
//   - error_log_opt_out_comment: a test logger option that tolerates error logs needs a comment naming the expected log
//   - error_wrap: wrap errors with context when returning them up a layer
//   - errorf_wrap_last: put %w at the end: "...: %w"
//   - failpoint_key_enum: failpoint keys are constants of the failpoint key enum
//   - file_name_catch_all: name files after their concern
//   - file_order: order values, types, functions and helpers in a file
//   - file_place_helper: a helper used in one file lives in that file
//   - file_place_method: methods live with their receiver type
//   - file_place_type: one type with methods per file, named after the type
//   - format_quote_verb: use %q for strings that need quoting
//   - func_goto: no goto
//   - func_helper_follows_caller: a helper follows its sole caller in the file
//   - func_line_of_sight: line of sight: the happy path stays at the left margin
//   - func_named_results: named results only where they document something
//   - func_return_early: return early: guard clauses, not nested ifs
//   - func_small_pointer_param: don't pass pointers to small values to save bytes
//   - func_variadic_params: prefer variadic ...T over []T parameters when callers usually pass a few items
//   - func_weighted_length: every function fits a weighted-line budget in which nested lines cost more
//   - goroutine_self_wait: if a function waits on its own goroutine, do the work directly
//   - http_json_helpers: JSON is encoded and decoded through shared generic helpers, not inline in each handler
//   - http_middleware_shape: middleware is func(http.Handler) http.Handler; its dependencies go to an outer function that returns it
//   - http_routes_file: all routes are registered in one routes.go file
//   - init_only_for_setup: use init only for initialization that declarations cannot express
//   - interface_unused: don't define an interface before a second implementation or a consumer needs it
//   - lock_named_mutex: no named mutex fields
//   - lock_unguarded_fields: unguarded, immutable fields are outside mu
//   - locked_suffix_earned: a function with the Locked or RLocked suffix touches fields inside mu
//   - log_actionable: log only actionable information
//   - log_key_style: log keys use one naming style.
//   - mutex_embedded_in_mu: a struct's mutex is embedded, unnamed, in a field named mu of anonymous struct type
//   - name_consistent_params: don't change a variable's name between functions for the same concept
//   - name_no_get_prefix: getters are named X, not GetX
//   - name_no_type: don't name variables after their types
//   - name_not_comment: a better name for a variable is hiding in its comment
//   - nolint_reason: explain why a nolint directive is safe
//   - options_field_doc: every Options field has a doc comment
//   - options_file: the Options struct lives in {component}_options.go
//   - options_pointer_tristate: a pointer field in Options is only for a genuine three-state value
//   - options_struct_name: the Options struct is named {Component}Options
//   - package_generic_name: a package is named for what it provides, never with a generic word
//   - package_unexported_default: unexported is the default; export only what other packages use
//   - proto_convert_location: proto-to-POGO conversion functions live in <component>/v1/convert.go
//   - signature_layout: a split signature has every parameter on one line or one parameter per line
//   - slice_empty_literal: declare empty slices as var s []T, not s := []T{}
//   - string_repeated_literals: no string literal repeated three or more times in a package
//   - test_compare_cmp: compare structs with cmp.Diff and protos with protocmp, not hand-written field checks
//   - test_duplicate_helpers: test helpers duplicated across a package's test files become a method on the relevant type
//   - test_failure_message: test failures say what was wrong
//   - test_frameworks: don't use testing frameworks or DSLs; use the standard testing package
//   - test_got_before_want: in a failure message, got comes before want
//   - test_logger: tests use the test logger, never a no-op or standard logger
//   - test_table_driven: prefer table-driven tests for many inputs to the same logic
//   - test_table_inline: write test cases inline in the range clause
//   - testify_assertions_only: assertions use testify/require and testify/assert only
//   - type_members_contiguous: keep a type and its members together
package style
