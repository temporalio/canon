// Package concurrency holds analyzers for goroutines, locks, channels, and synchronization.
//
// Analyzers
//
//   - atomic_functions: use atomic types instead of sync/atomic functions on raw fields.
//   - channel_direction: channel parameters are directional when the function only sends or only receives
//   - copy_lock: don't copy a value that contains a mutex, sync.WaitGroup, sync.Cond, strings.Builder or sync/atomic type
//   - empty_select: no select {} or busy loops with an empty default in production code.
//   - goroutine_exit: never start a goroutine without knowing when it will stop
//   - goroutine_lifecycle_ctx: a goroutine owned by a lifecycle component receives its lifecycleCtx
//   - goroutine_owner_has_lifecycle: a type that starts goroutines holds a lifecycleCtx
//   - goroutine_pool_arguments: a goroutine pool's constructor gets a bounded concurrency, a constant name and a metrics handler
//   - goroutine_send: goroutines send on buffered channels or select on ctx.Done()
//   - goroutine_waited: every long-running goroutine has a stop mechanism and something waits for it to exit
//   - guarded_fields_in_mu: every field the mutex guards is inside mu
//   - lock_blocking: no lock held across a blocking call
//   - lock_order: functions taking several locks document the lock order
//   - lock_unlock_paired: every Lock() or RLock() has a matching Unlock() or RUnlock()
//   - locked_caller_holds_lock: a *Locked function is called only while holding the write lock
//   - locked_no_relock: a *Locked or *RLocked method does not lock or unlock its own receiver's mu
//   - locked_suffix_earned: a function with the Locked or RLocked suffix touches fields inside mu
//   - mu_read_needs_lock: a function that reads x.mu.<field> locks x.mu or ends in Locked or RLocked
//   - mu_write_needs_lock: a function that writes x.mu.<field> calls x.mu.Lock() or ends in Locked
//   - mutex_embedded_in_mu: a struct's mutex is embedded, unnamed, in a field named mu of anonymous struct type
//   - no_bare_go: no unbounded goroutine creation; use the bounded goroutine pool
//   - no_constructor_goroutine: do not spawn goroutines in constructors or init
//   - no_named_mutex: no named mutex fields
//   - no_nil_channel: don't send to or receive from a nil channel
//   - no_self_wait: if a function waits on its own goroutine, do the work directly
//   - rlocked_caller_holds_lock: a *RLocked function is called only while holding either lock
//   - select_done: every blocking select also waits on ctx.Done()
//   - sender_closes: only the sender closes a channel
//   - spin_loop: no for loop that spins without blocking.
//   - synchronous_api: leave concurrency to the caller: exported functions are synchronous
//   - synchronous_functions: prefer synchronous functions; don't return a channel just to be asynchronous
//   - unguarded_fields_outside_mu: unguarded, immutable fields are outside mu
package concurrency
