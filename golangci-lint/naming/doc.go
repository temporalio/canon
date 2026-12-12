// Package naming holds analyzers for names in Go code.
//
// Analyzers
//
//   - consistent_parameter_names: don't change a variable's name between functions for the same concept
//   - generic_package_name: a package is named for what it provides, never with a generic word
//   - name_not_comment: a better name for a variable is hiding in its comment
//   - no_get_prefix: getters are named X, not GetX
//   - no_type_in_name: don't name variables after their types
package naming
