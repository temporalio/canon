// Package risk holds analyzers for Go code that can fail under additional conditions.
//
// Analyzers
//
//   - atomic_functions: use atomic types instead of sync/atomic functions on raw fields.
//   - context_db: database calls use the *Context variants with a deadline
//   - context_key_type: context keys are unexported, non-built-in types
//   - context_pebble_iter: Pebble iteration uses NewIterWithContext
//   - failpoint_wait_context: a failpoint's Wait gets t.Context()
//   - func_main_exits: only func main shuts the program down
//   - global_mutable: no mutable package-level variables
//   - goroutine_bare: no unbounded goroutine creation; use the bounded goroutine pool
//   - goroutine_constructor: do not spawn goroutines in constructors or init
//   - goroutine_exit: never start a goroutine without knowing when it will stop
//   - goroutine_lifecycle_ctx: a goroutine owned by a lifecycle component receives its lifecycleCtx
//   - goroutine_owner_has_lifecycle: a type that starts goroutines holds a lifecycleCtx
//   - goroutine_pool_arguments: a goroutine pool's constructor gets a bounded concurrency, a constant name and a metrics handler
//   - goroutine_send: goroutines send on buffered channels or select on ctx.Done()
//   - goroutine_waited: every long-running goroutine has a stop mechanism and something waits for it to exit
//   - http_client_timeout: no http.Get, http.Post or http.DefaultClient; use a client with a timeout
//   - http_default_mux: no http.Handle or http.HandleFunc on DefaultServeMux; use your own mux
//   - http_json_trailing: after decoding, check for trailing data (a second Decode returns io.EOF)
//   - http_json_unknown_fields: JSON decoders of request bodies call DisallowUnknownFields()
//   - http_listen_and_serve: no http.ListenAndServe or http.ListenAndServeTLS package functions
//   - http_server_error_helper: server errors go through one central helper that logs details and hides them from the client
//   - http_server_timeouts: every http.Server sets ReadTimeout, ReadHeaderTimeout, WriteTimeout and IdleTimeout
//   - lock_blocking: no lock held across a blocking call
//   - lock_order: functions taking several locks document the lock order
//   - map_keys_sorted: sort maps.Keys directly to ensure deterministic iteration
//   - option_defaults_first: ensureDefaults() is called at the start of the constructor
//   - panic_library: keep panic out of library code; return errors
//   - panic_with_logger: no panic() in production code where a logger is available
//   - proto_getter: read protocol buffer fields through their getters.
//   - select_done: every blocking select also waits on ctx.Done()
//   - signal_notify_context: handle termination with signal.NotifyContext in run
//   - struct_field_accessors: fields that have accessors are read through them, not directly
//   - test_max_wait: every unit test finishes within a bound, 3 minutes by default
//   - test_mock_clock_advance: advance an available quartz.Mock clock instead of using Eventually
//   - test_paths: no hardcoded or hand-made temporary paths in tests
//   - test_ports: no hardcoded ports in tests
//   - test_require_setup: use require for preconditions and setup checks
//   - test_specific_error: report tests that only assert the presence of an error
//   - time_duration_type: durations are time.Duration, never a bare number such as timeoutSecs
package risk
