package must

import (
	_ "net/http"
	"testing"
)

// environment is test infrastructure: it imports testing.
func environment(t *testing.T) int { return MustParse("6") }
