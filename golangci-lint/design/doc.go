// Package design holds analyzers for the testability, build, imports, and reuse of Go code.
//
// Analyzers
//
//   - assert_error_behaviour: assert errors for behaviour, not type
//   - black_box_tests: black-box tests use an external _test package
//   - clock_injected: production code takes time from an injected clock, such as a quartz.Clock
//   - consistent_semantics: each type uses value semantics or pointer semantics, never both
//   - constructor_calls_validate: the constructor calls Validate() or shares its code
//   - constructor_rejects_malformed: a constructor's non-nil error means the value is unusable
//   - constructor_required: a struct that isn't simple data has a New constructor
//   - context_in_struct: don't store a context.Context in a struct field
//   - core_api_no_proto: core interfaces and exported functions take and return POGOs, not protos
//   - critical_private_fields: a critical type has private fields with accessors that keep it valid
//   - custom_context_type: don't use custom context types, or interfaces other than context.Context, in function signatures
//   - dircycles: check for cyclic imports between sibling directory trees
//   - distinct_adjacent_parameters: APIs must be hard to misuse: no two adjacent parameters of the same type
//   - docker_tests_tagged: a test that needs Docker carries the integration build tag
//   - failpoints_over_interfaces: inject faults with failpoints, not ad-hoc test-only interfaces
//   - foundation_no_logging: foundation packages do not log
//   - import_boundary: packages inside an API boundary import nothing else of the tree around it
//   - in_band_error: no in-band errors: return an extra error or bool instead of -1, "" or nil
//   - integration_tag_tests_only: the integration build tag is used only on test files
//   - interface_for_mock: don't define an interface just so you can mock it
//   - layer_direction: imports go down the layers api, app, business, foundation, never up
//   - lifecycle_constructor_ctx: a lifecycle component's constructor takes lifecycleCtx context.Context first
//   - main_calls_run: main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error
//   - narrow_parameters: functions require only the behaviour they use: accept the narrowest interface
//   - new_server: NewServer takes every dependency as an argument and returns an http.Handler
//   - no_component_cycles: no import cycles between components; shared types go in the root types.go
//   - no_dependency_types_in_domain: the root domain package's declarations expose no types from outside the standard library
//   - no_exported_sentinel_errors: avoid sentinel errors as API
//   - no_global_dependencies: dependencies live on an application struct, injected rather than global
//   - no_nil_arguments: don't take nil as a meaningful argument
//   - no_os_globals: outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values
//   - no_same_layer_imports: packages in the same layer do not import each other
//   - options_ensure_defaults: every Options struct has a private ensureDefaults()
//   - pebble_no_context_wrapper: wrappers around Pebble get, set and delete take no context
//   - proto_conversion_error: converting from proto to POGO returns an error
//   - proto_import_edge: proto packages are imported only by v1 packages, gRPC servers and clients, and convert.go
//   - required_params_positional: required parameters are positional, never fields of an Options struct
//   - return_concrete_type: return concrete types, not interfaces
//   - root_stdlib_only: the root domain package imports only the standard library
//   - small_consumer_interfaces: interfaces are small and owned by the consumer
//   - synchronous_api: leave concurrency to the caller: exported functions are synchronous
//   - synchronous_functions: prefer synchronous functions; don't return a channel just to be asynchronous
//   - test_helper_build_tag: a test helper file that isn't _test.go has //go:build test_dep
//   - test_through_run: tests drive the program through run() end to end
//   - types_minimal_imports: types.go imports no implementation packages
//   - useful_zero_value: make the zero value useful
//   - valid_method: a Valid method is Valid(ctx) map[string]string, and request types decoded from JSON have one
//   - validate_method: a type validated at construction exposes Validate() error
//   - validated_constructor_error: a constructor of a type with invariants returns (T, error)
package design
