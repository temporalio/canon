package must

import (
	"regexp"

	"github.com/stretchr/testify/require"
)

// suiteCase is shared test code outside a _test.go file: it imports testify.
func suiteCase(t any) int {
	require.True(t, true)
	pattern := regexp.MustCompile(`[^a-z]+`)
	_ = pattern
	return MustParse("5")
}
