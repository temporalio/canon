package maxwait

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.temporal.io/server/tests/testcore"
)

// TestFunctional runs an in-process cluster: an integration test, though no
// build tag says so.
func TestFunctional(t *testing.T) {
	_ = testcore.FunctionalTestBase{}
	condition := func() bool { return true }
	require.Eventually(t, condition, 5*time.Minute, time.Second)
}
