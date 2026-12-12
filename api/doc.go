// Package api holds analyzers for API design and exported Go interfaces.
//
// Analyzers
//
//   - consistent_semantics: each type uses value semantics or pointer semantics, never both
//   - constructor_calls_validate: the constructor calls Validate() or shares its code
//   - constructor_name: a constructor of type T is named NewT, or New for the package's own type
//   - constructor_rejects_malformed: a constructor's non-nil error means the value is unusable
//   - constructor_required: a struct that isn't simple data has a New constructor
//   - critical_private_fields: a critical type has private fields with accessors that keep it valid
//   - distinct_adjacent_parameters: APIs must be hard to misuse: no two adjacent parameters of the same type
//   - field_accessors_only: fields that have accessors are read through them, not directly
//   - interface_for_mock: don't define an interface just so you can mock it
//   - named_results: named results only where they document something
//   - narrow_parameters: functions require only the behaviour they use: accept the narrowest interface
//   - no_nil_arguments: don't take nil as a meaningful argument
//   - pointer_to_small_value: don't pass pointers to small values to save bytes
//   - return_concrete_type: return concrete types, not interfaces
//   - small_consumer_interfaces: interfaces are small and owned by the consumer
//   - unexported_default: unexported is the default; export only what other packages use
//   - unused_interface: don't define an interface before a second implementation or a consumer needs it
//   - useful_zero_value: make the zero value useful
//   - validate_method: a type validated at construction exposes Validate() error
//   - validated_constructor_error: a constructor of a type with invariants returns (T, error)
//   - variadic_parameters: prefer variadic ...T over []T parameters when callers usually pass a few items
package api
