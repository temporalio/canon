package testonly

import (
	"strings"
	"testing"
)

func TestOnly(t *testing.T) {
	t.Parallel()
	_ = strings.ToUpper("only")
}
