package durations

import "github.com/stretchr/testify/require"

func comparisonArgs() (any, any, any) { return nil, 1, 2 }

func tupleCall() { require.Equal(comparisonArgs()) }
