package style

import (
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlacementStem(t *testing.T) {
	plain, err := parser.ParseFile(token.NewFileSet(), "poller.go", "package poller", parser.ParseComments)
	require.NoError(t, err)
	tagged, err := parser.ParseFile(token.NewFileSet(), "poller_fast.go", "//go:build fast\n\npackage poller", parser.ParseComments)
	require.NoError(t, err)

	require.True(t, matchesPlacementStem(plain, "poller.go", "poller"))
	require.True(t, matchesPlacementStem(plain, "poller_linux.go", "poller"))
	require.True(t, matchesPlacementStem(plain, "poller_amd64.go", "poller"))
	require.True(t, matchesPlacementStem(plain, "poller_linux_amd64.go", "poller"))
	require.False(t, matchesPlacementStem(plain, "poller_amd64_linux.go", "poller"))
	require.False(t, matchesPlacementStem(plain, "poller_fast.go", "poller"))
	require.True(t, matchesPlacementStem(tagged, "poller_fast.go", "poller"))
	require.False(t, matchesPlacementStem(tagged, "cache_fast.go", "poller"))
}
