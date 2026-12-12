package maxwait

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/workflow"
)

const longWait = 10 * time.Minute

func TestWaits(t *testing.T) {
	condition := func() bool { return true }
	require.Eventually(t, condition, 5*time.Minute, time.Second) // want "waits 5m0s, longer than the 3m0s a unit test may take"
	require.Eventually(t, condition, 3*time.Minute, time.Second)
	require.Eventually(t, condition, 3*time.Minute+time.Nanosecond, time.Second) // want "waits 3m0.000000001s"
	require.Never(t, condition, time.Hour, time.Second)                          // want "waits 1h0m0s"
	require.Eventually(t, condition, longWait, time.Second)                      // want "waits 10m0s"
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)               // want "waits 4m0s"
	defer cancel()
	_ = ctx
	wait := time.Hour
	require.Eventually(t, condition, wait, time.Second)
	keep(time.Hour)
	require.Eventually(t, condition, time.Second, time.Second, 1_000_000_000_000)
}

func keep(time.Duration) {}

func TestCallShapes(t *testing.T) {
	func() {}()
}

func TestVirtualTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		<-time.After(5 * time.Minute)
		time.Sleep(time.Hour)
	})
	workflowFn := func(ctx workflow.Context) error {
		_ = workflow.NewTimer(ctx, 24*time.Hour)
		return workflow.Sleep(ctx, time.Hour)
	}
	_ = workflowFn
	<-time.After(5 * time.Minute) // want "waits 5m0s"
}

func derive(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithCancel(parent)
}

// TestDeadlineArithmetic never waits on its long-lived contexts.
func TestDeadlineArithmetic(t *testing.T) {
	parent, cancel := context.WithTimeout(t.Context(), time.Hour)
	defer cancel()
	_, _ = parent.Deadline()
	t.Run("child", func(t *testing.T) {
		child, childCancel := derive(parent)
		defer childCancel()
		_, _ = child.Deadline()
		require.NoError(t, child.Err())
	})
	unused, unusedCancel := context.WithTimeout(t.Context(), time.Hour) // want "waits 1h0m0s"
	defer unusedCancel()
	_ = unused
	waited, waitedCancel := context.WithTimeout(t.Context(), time.Hour) // want "waits 1h0m0s"
	defer waitedCancel()
	<-waited.Done()
	passed, passedCancel := context.WithTimeout(t.Context(), time.Hour) // want "waits 1h0m0s"
	defer passedCancel()
	keepContext(passed)
	deep, deepCancel := context.WithTimeout(t.Context(), time.Hour) // want "waits 1h0m0s"
	defer deepCancel()
	one, _ := derive(deep)
	two, _ := derive(one)
	three, _ := derive(two)
	_, _ = three.Deadline()
	shallow, shallowCancel := context.WithTimeout(t.Context(), time.Hour)
	defer shallowCancel()
	first, _ := derive(shallow)
	second, _ := derive(first)
	_, _ = second.Deadline()
	nothing, nothingCancel := context.WithTimeout(t.Context(), time.Hour) // want "waits 1h0m0s"
	defer nothingCancel()
	var _ = nothing
	var later context.Context
	later, laterCancel := context.WithTimeout(t.Context(), time.Hour) // want "waits 1h0m0s"
	defer laterCancel()
	_ = later.Done()
	never, neverCancel := context.WithTimeout(t.Context(), time.Hour) // want "waits 1h0m0s"
	defer neverCancel()
	_ = never == nil
}

func keepContext(context.Context) {}

var pkgContext context.Context

// TestUnread sets a context nothing reads.
func TestUnread(t *testing.T) {
	var cancel context.CancelFunc
	pkgContext, cancel = context.WithTimeout(t.Context(), time.Hour) // want "waits 1h0m0s"
	cancel()
}
