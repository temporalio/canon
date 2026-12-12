// Package options holds analyzers for constructors and options.
//
// Analyzers
//
//   - ensure_defaults_first: ensureDefaults() is called at the start of the constructor
//   - options_ensure_defaults: every Options struct has a private ensureDefaults()
//   - options_field_doc: every Options field has a doc comment
//   - options_file: the Options struct lives in {component}_options.go
//   - options_pointer_tristate: a pointer field in Options is only for a genuine three-state value
//   - options_struct_name: the Options struct is named {Component}Options
//   - required_params_positional: required parameters are positional, never fields of an Options struct
package options
