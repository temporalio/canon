package literals

import "github.com/stretchr/testify/require"

func argv() []string {
	require.True(nil, true)
	return []string{"--ep", "a", "--ep", "b", "--ep", "c"}
}
