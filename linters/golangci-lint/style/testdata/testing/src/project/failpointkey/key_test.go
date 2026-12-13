package failpointkey

import (
	"testing"

	"example.com/failpoint"
	"example.com/failpoint/keys"
)

const localKey keys.Key = 1

func TestKeys(t *testing.T) {
	ctx := t.Context()
	_, fp := failpoint.Hold[error](ctx, keys.Key_STARTUP, failpoint.Always)
	_, fp = failpoint.Hold[error](ctx, (keys.Key_STARTUP), failpoint.Always)
	_, fp = failpoint.Hold[error](ctx, 1, failpoint.Always)                           // want "name the failpoint key with a constant of the example.com/failpoint/keys.Key enum"
	_, fp = failpoint.Hold[error](ctx, keys.Key(1), failpoint.Always) // want "name the failpoint key"
	_, fp = failpoint.Hold[error](ctx, localKey, failpoint.Always)                    // want "name the failpoint key"
	key := keys.Key_STARTUP
	_, fp = failpoint.Hold[error](ctx, key, failpoint.Always)
	_ = failpoint.Enabled(keys.Key_UNSPECIFIED)
	_ = failpoint.Fail[int](ctx, keys.Key_UNSPECIFIED, 2, failpoint.Always)
	_ = fp.Wait(ctx)
	other(1)
	f := failpoint.Enabled
	_ = f(1)
}

func other(keys.Key) {}
