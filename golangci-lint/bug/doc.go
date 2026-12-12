// Package bug holds analyzers for incorrect or insecure Go code.
//
// Analyzers
//
//   - benchmark_loop: benchmarks use b.Loop() or reset the timer correctly
//   - constant_time_compare: compare secrets in constant time
//   - copy_lock: don't copy a value that contains a mutex, sync.WaitGroup, sync.Cond, strings.Builder or sync/atomic type
//   - defer_in_loop: no defer inside a loop body.
//   - empty_select: no select {} or busy loops with an empty default in production code.
//   - error_compare_is: compare errors with errors.Is and errors.As, never == or a type assertion
//   - error_string_concat: combine errors with errors.Join or %w, not string concatenation.
//   - error_typed_nil: do not return a typed nil pointer as an error
//   - failpoint_handle_released: every blocking failpoint's handle is waited on and disabled
//   - float_equality: no floating-point equality comparisons.
//   - guarded_fields_in_mu: every field the mutex guards is inside mu
//   - historical_offset: convert a historical timestamp with the offset recorded at that time
//   - lock_unlock_paired: every Lock() or RLock() has a matching Unlock() or RUnlock()
//   - locked_caller_holds_lock: a *Locked function is called only while holding the write lock
//   - locked_no_relock: a *Locked or *RLocked method does not lock or unlock its own receiver's mu
//   - log_key_value: structured log calls use key-value pairs with constant keys.
//   - mu_read_needs_lock: a function that reads x.mu.<field> locks x.mu or ends in Locked or RLocked
//   - mu_write_needs_lock: a function that writes x.mu.<field> calls x.mu.Lock() or ends in Locked
//   - must_functions: a Must function panics on failure and is called only at package initialization or in tests
//   - no_error_text_inspection: never inspect err.Error() text
//   - no_hand_seeded_rng: do not seed random generators by hand for security purposes
//   - no_homemade_crypto: no home-made or unapproved cryptography
//   - no_nil_channel: don't send to or receive from a nil channel
//   - opaqueerrors: report replacement errors that may hide context cancellation
//   - parsedbounds: guard fixed indexes into parsed input with a length check
//   - proto_copy: do not copy protocol buffer messages by value.
//   - proto_equality: compare protocol buffer messages with proto.Equal.
//   - proto_time_unix_nanos: proto time fields convert only with time.Unix(0, ns) and t.UnixNano()
//   - recoverable_error_returned: a recoverable operational error is returned, never Fatal, DPanic or panic
//   - rlocked_caller_holds_lock: a *RLocked function is called only while holding either lock
//   - sender_closes: only the sender closes a channel
//   - shard_addtasks_converted: ShardContext.AddTasks needs an explicit logical-to-physical conversion
//   - skipped_duration_once: subtract AccumulatedSkippedDuration exactly once per value
//   - spin_loop: no for loop that spins without blocking.
//   - strconv_error: check strconv parse errors.
//   - testify_proto_equal: do not compare protocol buffer messages with testify's Equal.
//   - time_domain_mixing: no arithmetic or comparison between logical and physical timestamps
//   - unchecked_close: check Close, Flush and Sync errors on writable resources.
package bug
