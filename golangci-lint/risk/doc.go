// Package risk holds analyzers for Go code that can fail under additional conditions.
//
// Analyzers
//
//   - advance_mock_clock: advance an available quartz.Mock clock instead of using Eventually
//   - atomic_functions: use atomic types instead of sync/atomic functions on raw fields.
//   - client_timeout: no http.Get, http.Post or http.DefaultClient; use a client with a timeout
//   - context_key_type: context keys are unexported, non-built-in types
//   - db_context: database calls use the *Context variants with a deadline
//   - disallow_unknown_fields: JSON decoders of request bodies call DisallowUnknownFields()
//   - duration_type: durations are time.Duration, never a bare number such as timeoutSecs
//   - ensure_defaults_first: ensureDefaults() is called at the start of the constructor
//   - failpoint_wait_context: a failpoint's Wait gets t.Context()
//   - field_accessors_only: fields that have accessors are read through them, not directly
//   - goroutine_exit: never start a goroutine without knowing when it will stop
//   - goroutine_lifecycle_ctx: a goroutine owned by a lifecycle component receives its lifecycleCtx
//   - goroutine_owner_has_lifecycle: a type that starts goroutines holds a lifecycleCtx
//   - goroutine_pool_arguments: a goroutine pool's constructor gets a bounded concurrency, a constant name and a metrics handler
//   - goroutine_send: goroutines send on buffered channels or select on ctx.Done()
//   - goroutine_waited: every long-running goroutine has a stop mechanism and something waits for it to exit
//   - lock_blocking: no lock held across a blocking call
//   - lock_order: functions taking several locks document the lock order
//   - mutable_globals: no mutable package-level variables
//   - no_bare_go: no unbounded goroutine creation; use the bounded goroutine pool
//   - no_constructor_goroutine: do not spawn goroutines in constructors or init
//   - no_default_mux: no http.Handle or http.HandleFunc on DefaultServeMux; use your own mux
//   - no_library_panic: keep panic out of library code; return errors
//   - no_listen_and_serve: no http.ListenAndServe or http.ListenAndServeTLS package functions
//   - no_panic_with_logger: no panic() in production code where a logger is available
//   - only_main_exits: only func main shuts the program down
//   - pebble_iter_context: Pebble iteration uses NewIterWithContext
//   - proto_getter: read protocol buffer fields through their getters.
//   - require_in_setup: use require for preconditions and setup checks
//   - select_done: every blocking select also waits on ctx.Done()
//   - server_error_helper: server errors go through one central helper that logs details and hides them from the client
//   - server_timeouts: every http.Server sets ReadTimeout, ReadHeaderTimeout, WriteTimeout and IdleTimeout
//   - signal_notify_context: handle termination with signal.NotifyContext in run
//   - specificerror: report tests that only assert the presence of an error
//   - test_max_wait: every unit test finishes within a bound, 3 minutes by default
//   - test_paths: no hardcoded or hand-made temporary paths in tests
//   - test_ports: no hardcoded ports in tests
//   - trailing_json: after decoding, check for trailing data (a second Decode returns io.EOF)
package risk
