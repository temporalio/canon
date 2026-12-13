package mockclock

import (
	"testing"
	"time"

	"github.com/coder/quartz"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"example.com/testkit"
)

func TestWithMock(t *testing.T) {
	clock := quartz.NewMock(t)
	clock.Advance(time.Second)
	require.Eventually(t, func() bool { return true }, time.Second, time.Millisecond)     // want "advance the mock clock instead of polling with Eventually"
	assert.Eventually(t, func() bool { return true }, time.Second, time.Millisecond)      // want "advance the mock clock instead of polling with Eventually"
	require.EventuallyWithT(t, func(*require.CollectT) {}, time.Second, time.Millisecond) // want "polling with EventuallyWithT"
	require.Never(t, func() bool { return false }, time.Second, time.Millisecond)
}

func TestWithTestxClock(t *testing.T) {
	clock := testkit.NewClock(t)
	_ = clock
	require.Eventually(t, func() bool { return true }, time.Second, time.Millisecond) // want "advance the mock clock"
}

func TestWithoutMock(t *testing.T) {
	require.Eventually(t, func() bool { return true }, time.Second, time.Millisecond)
}

type clockSuite struct {
	suite.Suite
	clock *quartz.Mock
}

func (s *clockSuite) TestUsesField() {
	s.clock.Advance(time.Second)
	s.Eventually(func() bool { return true }, time.Second, time.Millisecond) // want "advance the mock clock"
}

func (s *clockSuite) TestIgnoresField() {
	s.Eventually(func() bool { return true }, time.Second, time.Millisecond)
}

func eventually(f func() bool) {}

func TestLocalEventually(t *testing.T) {
	_ = quartz.NewMock(t)
	eventually(func() bool { return true })
}
