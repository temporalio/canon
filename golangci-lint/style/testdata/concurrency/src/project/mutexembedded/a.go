package mutexembedded

import (
	"strings"
	"sync"
)

type good struct {
	mu struct {
		sync.Mutex
		count int
	}
}

type bad struct {
	sync.RWMutex // want "embed the mutex in a field named mu"
	count        int
}

type pointer struct {
	*sync.Mutex // want "embed the mutex in a field named mu"
}

type wrongName struct {
	inner struct {
		sync.Mutex // want "embed the mutex in a field named mu"
	}
	a, mu struct{ sync.Mutex } // want "embed the mutex in a field named mu"
}

type notMutex struct {
	strings.Builder
	sync.WaitGroup
	error
	*int
	named sync.Mutex
}

var _ = []any{good{}, bad{}, pointer{}, wrongName{}, notMutex{}}
