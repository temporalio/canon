package optout

import (
	"testing"

	"example.com/testkit"
)

func TestOptOut(t *testing.T) {
	_ = testkit.NewTestLogger(t, testkit.DontFailOnError)

	// The corruption check logs "replica corrupted" at error level.
	_ = testkit.NewTestLogger(t, testkit.DontFailOnError)
	_ = testkit.NewTestLogger(t, testkit.DontFailOnError) /* Expects "replica corrupted". */

	/*
		Expects a multi-line
		explanation.
	*/
	_ = testkit.NewTestLogger(t, testkit.DontFailOnError)

	//lint:ignore some-rule because
	_ = testkit.NewTestLogger(t, testkit.DontFailOnError)

	//go:generate true
	_ = testkit.NewTestLogger(t, testkit.DontFailOnError)

	//nolint:all
	_ = testkit.NewTestLogger(t, testkit.DontFailOnError)
}
