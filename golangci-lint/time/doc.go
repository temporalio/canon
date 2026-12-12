// Package time holds analyzers for timestamps, durations, and clocks.
//
// Analyzers
//
//   - clock_injected: production code takes time from an injected clock, such as a quartz.Clock
//   - duration_type: durations are time.Duration, never a bare number such as timeoutSecs
//   - historical_offset: convert a historical timestamp with the offset recorded at that time
//   - shard_addtasks_converted: ShardContext.AddTasks needs an explicit logical-to-physical conversion
//   - skipped_duration_once: subtract AccumulatedSkippedDuration exactly once per value
//   - time_domain_mixing: no arithmetic or comparison between logical and physical timestamps
package time
