package assertionlib

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gotest.tools/v3/assert" // want "assert with testify/require or testify/assert, not gotest.tools/v3/assert"
)

func TestCheck(t *testing.T) {
	assert.Equal(t, 1, 1)
	require.NoError(t, nil)
}
