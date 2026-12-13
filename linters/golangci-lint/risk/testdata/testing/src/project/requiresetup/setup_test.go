package requiresetup

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type thingSuite struct {
	suite.Suite
}

func (s *thingSuite) SetupTest() {
	s.Assert().NoError(nil)    // want "use require, not assert, in SetupTest: a failed setup check must stop the test"
	assert.NoError(s.T(), nil) // want "use require, not assert, in SetupTest"
	require.NoError(s.T(), nil)
	s.NoError(nil)
}

func (s *thingSuite) setupMocks(register func(func() error)) {
	register(func() error {
		s.Assert().NoError(nil)
		return nil
	})
	check := func() { assert.NoError(s.T(), nil) }
	_ = check
	func() {
		s.Assert().NoError(nil) // want "use require, not assert, in setupMocks"
	}()
	(func() { assert.NoError(s.T(), nil) })() // want "use require, not assert, in setupMocks"
}

func (s *thingSuite) TestThing() {
	assert.NoError(s.T(), nil)
}

func setupThing(t *testing.T) {
	assert.NoError(t, nil) // want "use require, not assert, in setupThing"
}

func newTestThing(t *testing.T) {
	assert.Error(t, nil) // want "use require, not assert, in newTestThing"
	_ = len("x")
}

func TestPlain(t *testing.T) {
	setupThing(t)
	newTestThing(t)
	assert.NoError(t, nil)
}
