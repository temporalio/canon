//go:build test_dep

package assertionlib

import "gotest.tools/v3/assert"

func Check() { assert.Equal(nil, 1, 1) }
