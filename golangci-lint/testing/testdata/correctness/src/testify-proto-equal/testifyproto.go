package testifyproto

import (
	"example.com/pb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type S struct {
	suite.Suite
}

func a(t any, x, y *pb.Message, v pb.Message, s *S) {
	assert.Equal(t, x, y)        // want "testify compares messages"
	assert.Equalf(t, x, y, "m")  // want "testify compares messages"
	require.EqualValues(t, v, v) // want "testify compares messages"
	assert.Equal(t, 1, 2)
	assert.True(t, x)
	s.Equal(x, y)   // want "testify compares messages"
	s.Exactly(x, y) // want "testify compares messages"
	assert.Equal(t, 1, 2, "x: %v", x)
	assert.Equalf(t, 1, 2, "x: %v", x)
	s.Equal(1, 2, x)
	assert.Equal(x, 1, 2)
	assert.Equal(t, 1, x) // want "testify compares messages"
	local(x, y)
	func() {}()
	_ = len("x")
}

func local(a, b any) {}
