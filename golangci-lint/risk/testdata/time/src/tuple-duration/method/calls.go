package durations

import (
	"time"

	"github.com/stretchr/testify/assert"
)

func comparedPair() (any, any) { return 1, 2 }

func dateArgs() (int, time.Month, int, int, int, int, int, *time.Location) {
	return 2026, time.January, 1, 0, 0, 0, 0, time.UTC
}

func tupleCalls() {
	assert.New(nil).Equal(comparedPair())
	_ = time.Date(dateArgs())
}
