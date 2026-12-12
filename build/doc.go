// Package build holds analyzers for Go build configuration and build constraints.
//
// The integration_tag_tests_only rule also reads files excluded by the build
// from disk. golangci-lint loads no directory
// whose files the build excludes all, so those files are not checked.
//
// Analyzers
//
//   - integration_tag_tests_only: the integration build tag is used only on test files
//   - test_helper_build_tag: a test helper file that isn't _test.go has //go:build test_dep
package build
