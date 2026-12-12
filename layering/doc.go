// Package layering holds analyzers for package boundaries and dependencies.
// The dircycles rule checks for cyclic imports between sibling directory trees
// in a Go module.
//
// The root domain package is the package at the module path, unless the
// root flag of a rule's analyzer names another package path.
//
// Analyzers
//
//   - dircycles: check for cyclic imports between sibling directory trees
//   - foundation_no_logging: foundation packages do not log
//   - import_boundary: packages inside an API boundary import nothing else of the tree around it
//   - layer_direction: imports go down the layers api, app, business, foundation, never up
//   - no_component_cycles: no import cycles between components; shared types go in the root types.go
//   - no_dependency_types_in_domain: the root domain package's declarations expose no types from outside the standard library
//   - no_same_layer_imports: packages in the same layer do not import each other
//   - root_stdlib_only: the root domain package imports only the standard library
//   - types_minimal_imports: types.go imports no implementation packages
package layering
