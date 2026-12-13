package ctorgo

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func run() {}

type Server struct{}

func NewServer() *Server {
	go run() // want `NewServer starts a goroutine; let the caller start it`
	return &Server{}
}

func init() {
	go run() // want `init starts a goroutine; let the caller start it`
}

func newThing() *Server {
	start := func() { go run() }
	start()
	return nil
}

func Start() { go run() }

type S struct{}

func (S) init() { go run() }

func (S) NewChild() *Server {
	go run() // want `NewChild starts a goroutine; let the caller start it`
	return nil
}

func newPair() (a, b int) {
	go run() // want `newPair starts a goroutine; let the caller start it`
	return 1, 2
}

// NewTestServer starts a server for the test and stops it at cleanup; it
// constructs nothing.
func NewTestServer(t *testing.T) {
	go run()
	t.Cleanup(run)
}

func poll(ctx context.Context) { <-ctx.Done() }

type poller struct{}

// newPoller's cleanup stops the poll loop and waits for it.
func newPoller(t *testing.T) *poller {
	pollerCtx, stopPolling := context.WithCancel(context.Background())
	pollerDone := make(chan struct{})
	go func() {
		defer close(pollerDone)
		poll(pollerCtx)
	}()
	t.Cleanup(func() {
		stopPolling()
		<-pollerDone
	})
	return &poller{}
}

// newCancelled's cleanup cancels the goroutine's context.
func newCancelled(tb testing.TB) *poller {
	ctx, cancel := context.WithCancel(context.Background())
	go poll(ctx)
	tb.Cleanup(cancel)
	return nil
}

var count int

// newUnrelated's cleanup has nothing to do with the goroutine.
func newUnrelated(t *testing.T) *poller {
	count = 0
	var other, unused = make(chan int), 0
	_ = unused
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_ = errors.New("x").Error()
	go func() { // want `newUnrelated starts a goroutine; let the caller start it`
		inner := 1
		_ = inner
		poll(ctx)
	}()
	t.Cleanup(func() {
		inner := 2
		_ = inner
		close(other)
	})
	t.Log(ctx)
	return nil
}

// newUncleaned registers no cleanup.
func newUncleaned(t *testing.T) *poller {
	done := make(chan struct{})
	go func() { close(done) }() // want `newUncleaned starts a goroutine; let the caller start it`
	t.Log(done)
	return nil
}

// newWaited's cleanup waits for the goroutine.
func newWaited(b *testing.B) *poller {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
	}()
	b.Cleanup(wg.Wait)
	return nil
}
