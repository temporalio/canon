package domain

import (
	lock "sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

func Run(ch chan int) { // want "uses a channel type"
	go func() {}() // want "starts a goroutine"
	ch <- 1        // want "sends on a channel"
	<-ch           // want "receives from a channel"
	for range ch { // want "ranges over a channel"
	}
	select { // want "uses select"
	case <-ch: // want "receives from a channel"
	default:
	}
}

var _ lock.Mutex             // want "uses sync.Mutex"
var _ atomic.Int64           // want "uses sync/atomic.Int64"
var _ = errgroup.WithContext // want "uses golang.org/x/sync/errgroup.WithContext"

var (
	once lock.Once
	_    = once.Do
	_    = lock.OnceFunc(func() {})
	_    = lock.OnceValue(func() int { return 42 })
	_    = lock.OnceValues(func() (int, error) { return 42, nil })
)
