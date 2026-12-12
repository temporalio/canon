// Package errors holds analyzers for error handling, reporting, and propagation.
//
// Analyzers
//
//   - assert_error_behaviour: assert errors for behaviour, not type
//   - error_compare_is: compare errors with errors.Is and errors.As, never == or a type assertion
//   - error_string_concat: combine errors with errors.Join or %w, not string concatenation.
//   - error_typed_nil: do not return a typed nil pointer as an error
//   - errorf_wrap_last: put %w at the end: "...: %w"
//   - handle_errors_once: handle an error once: either log it or return it, never both
//   - in_band_error: no in-band errors: return an extra error or bool instead of -1, "" or nil
//   - must_functions: a Must function panics on failure and is called only at package initialization or in tests
//   - no_error_text_inspection: never inspect err.Error() text
//   - no_exported_sentinel_errors: avoid sentinel errors as API
//   - no_library_panic: keep panic out of library code; return errors
//   - no_panic_with_logger: no panic() in production code where a logger is available
//   - opaqueerrors: report replacement errors that may hide context cancellation
//   - recoverable_error_returned: a recoverable operational error is returned, never Fatal, DPanic or panic
//   - strconv_error: check strconv parse errors.
//   - unchecked_close: check Close, Flush and Sync errors on writable resources.
//   - wrap_errors: wrap errors with context when returning them up a layer
package errors
