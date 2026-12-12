package copylock

import "sync"

type guarded struct {
	mu sync.Mutex
	n  int
}

func byValue(g guarded) {} // want "parameter copies a value of type guarded, which contains sync.Mutex"

func suppressed(g guarded) {} //nolint:govet // a snapshot
