package typednil

import "github.com/stretchr/testify/require"

type MyErr struct{}

func (*MyErr) Error() string { return "" }

func requiredTuple(err error, args func() (any, bool)) error {
	found, ok := err.(*MyErr)
	_ = ok
	require.True(args())
	return found // want `a nil \*tuple-typed-nil.MyErr returned as an error is not a nil error`
}
