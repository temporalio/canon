package failpointhandle

import (
	"testing"

	"example.com/failpoint"
	"example.com/failpoint/keys"
)

const key = keys.Key_STARTUP

type holder struct {
	fp *failpoint.Failpoint[error]
}

func TestHandles(t *testing.T) {
	ctx, good := failpoint.Hold[error](t.Context(), key, failpoint.Always)
	_ = good.Wait(ctx)
	good.Disable()

	_, viaChannel := failpoint.Hold[error](ctx, key, failpoint.Always)
	<-viaChannel.Done()
	defer viaChannel.Disable()

	_, noDisable := failpoint.Hold[error](ctx, key, failpoint.Always) // want "the test never disables failpoint handle noDisable"
	_ = noDisable.Wait(ctx)

	_, noWait := failpoint.Hold[error](ctx, key, failpoint.Always) // want "the test never waits on failpoint handle noWait"
	noWait.Disable()

	_, _ = failpoint.Hold[error](ctx, key, failpoint.Always) // want "keep the failpoint handle so the test can wait on it and disable it"

	failpoint.Hold[error](ctx, key, failpoint.Always) // want "keep the failpoint handle"

	var h holder
	_, h.fp = failpoint.Hold[error](ctx, key, failpoint.Always)

	ctx = failpoint.Fail[int](ctx, key, 1, failpoint.Always)
	_ = ctx
	var other func()
	other = func() {}
	other()
	f := func() *failpoint.Failpoint[error] { return nil }
	f().Disable()
}
