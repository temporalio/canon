//go:build test_dep

// Package comments and other comments come after the constraint.
package panicwithlogger

// TestCluster sets up a database for tests: a test utility, built only with
// test_dep and so excluded from production builds.
type TestCluster struct{ logger *Logger }

func (c *TestCluster) CreateDatabase(err error) {
	if err != nil {
		panic(err)
	}
}
