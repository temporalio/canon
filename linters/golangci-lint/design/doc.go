// Package design holds analyzers for the testability, build, imports, and reuse of Go code.
//
// Analyzers
//
//   - build_integration_tests: the integration build tag is used only on test files
//   - constructor_calls_validate: the constructor calls Validate() or shares its code
//   - constructor_lifecycle_ctx: a lifecycle component's constructor takes lifecycleCtx context.Context first
//   - constructor_rejects_malformed: a constructor's non-nil error means the value is unusable
//   - constructor_required: a struct that isn't simple data has a New constructor
//   - constructor_validate_method: a type validated at construction exposes Validate() error
//   - constructor_validation_error: a constructor of a type with invariants returns (T, error)
//   - context_custom_type: don't use custom context types, or interfaces other than context.Context, in function signatures
//   - context_in_struct: don't store a context.Context in a struct field
//   - context_pebble_wrapper: wrappers around Pebble get, set and delete take no context
//   - core_imports: core packages keep same-module imports inside the core and receive facts as values
//   - core_no_concurrency: core packages do not start goroutines or synchronize; the shell owns concurrency
//   - core_no_context: core packages take no context; return effects for the shell to perform
//   - enum_owned_conversion: values of an enum type come from its owning package, which validates them
//   - error_assert_behaviour: assert errors for behaviour, not type
//   - error_exported_sentinels: avoid sentinel errors as API
//   - error_in_band: no in-band errors: return an extra error or bool instead of -1, "" or nil
//   - failpoints_over_interfaces: inject faults with failpoints, not ad-hoc test-only interfaces
//   - func_concrete_result: return concrete types, not interfaces
//   - func_distinct_params: APIs must be hard to misuse: no two adjacent parameters of the same type
//   - func_nil_arguments: don't take nil as a meaningful argument
//   - func_synchronous: prefer synchronous functions; don't return a channel just to be asynchronous
//   - func_synchronous_api: leave concurrency to the caller: exported functions are synchronous
//   - global_dependencies: dependencies live on an application struct, injected rather than global
//   - global_os: outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values
//   - http_server_constructor: NewServer takes every dependency as an argument and returns an http.Handler
//   - http_valid_method: a Valid method is Valid(ctx) map[string]string, and request types decoded from JSON have one
//   - import_boundary: packages inside an API boundary import nothing else of the tree around it
//   - import_component_cycles: no import cycles between components; shared types go in the root types.go
//   - import_directory_cycles: check for cyclic imports between sibling directory trees
//   - import_layer_direction: imports go down the layers api, app, business, foundation, never up
//   - import_root_stdlib: the root domain package imports only the standard library
//   - import_same_layer: packages in the same layer do not import each other
//   - import_types_minimal: types.go imports no implementation packages
//   - interface_for_mock: don't define an interface just so you can mock it
//   - interface_narrow_params: functions require only the behaviour they use: accept the narrowest interface
//   - interface_small_consumer: interfaces are small and owned by the consumer
//   - log_foundation: foundation packages do not log
//   - main_calls_run: main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error
//   - option_required_params: required parameters are positional, never fields of an Options struct
//   - options_ensure_defaults: every Options struct has a private ensureDefaults()
//   - package_domain_types: the root domain package's declarations expose no types from outside the standard library
//   - proto_conversion_error: converting from proto to POGO returns an error
//   - proto_core_api: core interfaces and exported functions take and return POGOs, not protos
//   - proto_import_edge: proto packages are imported only by v1 packages, gRPC servers and clients, and convert.go
//   - struct_critical_fields: a critical type has private fields with accessors that keep it valid
//   - test_black_box: black-box tests use an external _test package
//   - test_docker_tag: a test that needs Docker carries the integration build tag
//   - test_helper_build_tag: a test helper file that isn't _test.go has //go:build test_dep
//   - test_through_run: tests drive the program through run() end to end
//   - time_clock_injected: production code takes time from an injected clock, such as a quartz.Clock
//   - type_consistent_semantics: each type uses value semantics or pointer semantics, never both
//   - type_useful_zero_value: make the zero value useful
//
// The core_no_context setting allow-context-parameters defaults to false.
// Set it to true to allow context.Context in signatures and direct forwarding
// to functions, methods, and interfaces declared in packages matching core-dirs.
// A context result from a core call may be returned directly. A function literal
// may capture a context when its body consists of a single core call.
package design
