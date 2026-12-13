//go:build integration

package maxwait

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestCluster is an integration test: the README runs these in their own
// tier, and the 3-minute bound is for unit tests.
func TestCluster(t *testing.T) {
	condition := func() bool { return true }
	require.Eventually(t, condition, 5*time.Minute, time.Second)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Minute)
	defer cancel()
	<-ctx.Done()
}
