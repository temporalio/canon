// Package context holds analyzers for context propagation and cancellation.
//
// Analyzers
//
//   - context_in_struct: don't store a context.Context in a struct field
//   - context_key_type: context keys are unexported, non-built-in types
//   - custom_context_type: don't use custom context types, or interfaces other than context.Context, in function signatures
//   - db_context: database calls use the *Context variants with a deadline
//   - lifecycle_constructor_ctx: a lifecycle component's constructor takes lifecycleCtx context.Context first
//   - pebble_iter_context: Pebble iteration uses NewIterWithContext
//   - pebble_no_context_wrapper: wrappers around Pebble get, set and delete take no context
package context
