// Package testing holds analyzers for Go tests and test infrastructure.
//
// The specificerror analyzer reports tests that assert only that a rejection happened.
// A test whose only checks on an error are Error, NotNil or NotEmpty passes for
// any rejection, including the wrong one. The analyzer treats other uses of the
// same value as evidence that the test checks it, except for presence and size checks
// such as NoError, Nil, Empty and Len.
//
// Analyzers
//
//   - advance_mock_clock: advance an available quartz.Mock clock instead of using Eventually
//   - benchmark_loop: benchmarks use b.Loop() or reset the timer correctly
//   - black_box_tests: black-box tests use an external _test package
//   - docker_tests_tagged: a test that needs Docker carries the integration build tag
//   - duplicated_test_helpers: test helpers duplicated across a package's test files become a method on the relevant type
//   - error_log_opt_out_comment: a test logger option that tolerates error logs needs a comment naming the expected log
//   - failpoint_handle_released: every blocking failpoint's handle is waited on and disabled
//   - failpoint_key_enum: failpoint keys are constants of the failpoint key enum
//   - failpoint_wait_context: a failpoint's Wait gets t.Context()
//   - failpoints_over_interfaces: inject faults with failpoints, not ad-hoc test-only interfaces
//   - got_before_want: in a failure message, got comes before want
//   - no_test_frameworks: don't use testing frameworks or DSLs; use the standard testing package
//   - require_in_setup: use require for preconditions and setup checks
//   - specificerror: report tests that only assert the presence of an error
//   - test_compare_cmp: compare structs with cmp.Diff and protos with protocmp, not hand-written field checks
//   - test_failure_message: test failures say what was wrong
//   - test_logger: tests use the test logger, never a no-op or standard logger
//   - test_max_wait: every unit test finishes within a bound, 3 minutes by default
//   - test_paths: no hardcoded or hand-made temporary paths in tests
//   - test_ports: no hardcoded ports in tests
//   - test_table_driven: prefer table-driven tests for many inputs to the same logic
//   - test_through_run: tests drive the program through run() end to end
//   - testify_assertions_only: assertions use testify/require and testify/assert only
//   - testify_proto_equal: do not compare protocol buffer messages with testify's Equal.
package testing
