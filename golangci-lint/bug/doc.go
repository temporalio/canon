// Package bug holds analyzers for incorrect or insecure Go code.
//
// Analyzers
//
//   - benchmark_loop: benchmarks use b.Loop() or reset the timer correctly
//   - channel_nil: don't send to or receive from a nil channel
//   - channel_sender_closes: only the sender closes a channel
//   - crypto_constant_time: compare secrets in constant time
//   - crypto_homemade: no home-made or unapproved cryptography
//   - crypto_manual_seed: do not seed random generators by hand for security purposes
//   - defer_in_loop: no defer inside a loop body.
//   - error_compare_is: compare errors with errors.Is and errors.As, never == or a type assertion
//   - error_opaque: report replacement errors that may hide context cancellation
//   - error_recoverable_return: a recoverable operational error is returned, never Fatal, DPanic or panic
//   - error_strconv: check strconv parse errors.
//   - error_string_concat: combine errors with errors.Join or %w, not string concatenation.
//   - error_text_inspection: never inspect err.Error() text
//   - error_typed_nil: do not return a typed nil pointer as an error
//   - error_unchecked_close: check Close, Flush and Sync errors on writable resources.
//   - failpoint_handle_released: every blocking failpoint's handle is waited on and disabled
//   - float_equality: no floating-point equality comparisons.
//   - func_must_prefix: a Must function panics on failure and is called only at package initialization or in tests
//   - lock_copy: don't copy a value that contains a mutex, sync.WaitGroup, sync.Cond, strings.Builder or sync/atomic type
//   - lock_guarded_fields: every field the mutex guards is inside mu
//   - lock_mu_read: a function that reads x.mu.<field> locks x.mu or ends in Locked or RLocked
//   - lock_mu_write: a function that writes x.mu.<field> calls x.mu.Lock() or ends in Locked
//   - lock_unlock_paired: every Lock() or RLock() has a matching Unlock() or RUnlock()
//   - locked_caller_holds_lock: a *Locked function is called only while holding the write lock
//   - locked_no_relock: a *Locked or *RLocked method does not lock or unlock its own receiver's mu
//   - log_key_value: structured log calls use key-value pairs with constant keys.
//   - loop_spin: no for loop that spins without blocking.
//   - proto_copy: do not copy protocol buffer messages by value.
//   - proto_equality: compare protocol buffer messages with proto.Equal.
//   - proto_time_unix_nanos: proto time fields convert only with time.Unix(0, ns) and t.UnixNano()
//   - rlocked_caller_holds_lock: a *RLocked function is called only while holding either lock
//   - select_empty: no select {} or busy loops with an empty default in production code.
//   - slice_parsed_bounds: guard fixed indexes into parsed input with a length check
//   - testify_proto_equal: do not compare protocol buffer messages with testify's Equal.
//   - time_domain_mixing: no arithmetic or comparison between logical and physical timestamps
//   - time_historical_offset: convert a historical timestamp with the offset recorded at that time
//   - time_shard_addtasks: ShardContext.AddTasks needs an explicit logical-to-physical conversion
//   - time_skipped_duration_once: subtract AccumulatedSkippedDuration exactly once per value
package bug
