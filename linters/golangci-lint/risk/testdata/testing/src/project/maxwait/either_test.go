//go:build integration || !windows

package maxwait

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestEither also builds without the integration tag, so it runs with the
// unit tests.
func TestEither(t *testing.T) {
	condition := func() bool { return true }
	require.Eventually(t, condition, 5*time.Minute, time.Second) // want "waits 5m0s, longer than the 3m0s a unit test may take"
}
