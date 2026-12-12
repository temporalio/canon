package must

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMust(t *testing.T) { MustParse("5") }

// mustMarshal stops the test on failure, as the Google guide allows.
func mustMarshal(t *testing.T, s string) int {
	t.Helper()
	if s == "" {
		t.Fatal("empty")
	}
	return 1
}

func mustRequire(t *testing.T, err error) int {
	t.Helper()
	require.True(t, err == nil)
	return 1
}

func mustQuietTest(t *testing.T, s string) int { // want `mustQuietTest is named Must but never stops the program or test on failure`
	t.Helper()
	t.Log(s)
	return 1
}
