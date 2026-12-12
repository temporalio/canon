package failpointwait

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"example.com/failpoint"
	"example.com/failpoint/keys"
)

type waiter struct{}

func (waiter) Wait(ctx context.Context) error { return nil }

type waitSuite struct {
	suite.Suite
}

func (s *waitSuite) TestWait() {
	_, fp := failpoint.Hold[error](s.T().Context(), keys.Key_UNSPECIFIED, failpoint.Always)
	_ = fp.Wait(s.T().Context())
	fp.Disable()
}

func TestWait(t *testing.T) {
	ctx, fp := failpoint.Hold[error](t.Context(), keys.Key_UNSPECIFIED, failpoint.Always)
	defer fp.Disable()
	_ = fp.Wait(t.Context())
	_ = fp.Wait(context.Background()) // want "pass t.Context\\(\\) so the wait ends with the test"
	_ = fp.Wait(ctx)                  // want "pass t.Context\\(\\)"
	var tb testing.TB = t
	_ = fp.Wait(tb.Context())
	_ = waiter{}.Wait(ctx)
	contextOf := func() context.Context { return ctx }
	_ = fp.Wait(contextOf()) // want "pass t.Context\\(\\)"
}
