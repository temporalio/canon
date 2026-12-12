package goroutinewaited

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func worker() {
	for {
	}
}

func helper() {}

func f(wg *sync.WaitGroup, ch chan int, done chan struct{}) {
	go func() { // want "long-running goroutine never signals that it exited; nothing can wait for it"
		for {
		}
	}()
	go func() {
		defer wg.Done()
		for {
		}
	}()
	go func() {
		defer close(done)
		for {
		}
	}()
	go func() {
		for {
			ch <- 1
		}
	}()
	go func() {
		for i := 0; i < 3; i++ {
		}
	}()
	go worker() // want "long-running goroutine never signals"
	go fmt.Println("x")
	fn := func() {}
	go fn()
	go func() { // want "long-running goroutine never signals"
		for {
			println("x")
			helper()
			wg.Wait()
			func() {}()
		}
	}()
}

func counted(wg *sync.WaitGroup, limit int64) {
	var running atomic.Int64
	var plain int64
	running.Add(1)
	go func() {
		defer running.Add(-1)
		for {
		}
	}()
	go func() {
		defer atomic.AddInt64(&plain, -1)
		for {
		}
	}()
	go func() {
		defer wg.Add(-1)
		for {
		}
	}()
	go func() { // want "long-running goroutine never signals"
		running.Add(1)
		running.Add(limit)
		running.Add(0)
		_ = running.Load()
		var other counter
		other.Add(-1)
		other.AddNone()
		_ = fmt.Errorf("x").Error()
		for {
		}
	}()
	for running.Load() > 0 {
	}
}

type counter struct{}

func (counter) Add(int) {}

func (counter) AddNone() {}

// provider stops its refresher with a handshake: Close's send on the
// unbuffered stop channel completes only when the refresher takes it and
// returns.
type provider struct {
	stop   chan bool
	quit   chan struct{}
	queued chan bool
	closed chan bool
	tick   chan int
}

func newProvider() *provider {
	p := &provider{quit: make(chan struct{}, 0), queued: make(chan bool, 1), tick: make(chan int)}
	p.stop = make(chan bool)
	p.closed = make(chan bool)
	var sizes = map[string]int{"a": 1}
	_ = sizes
	counts := make(map[string]int)
	_ = counts
	go p.refresh()
	go p.refreshQuit()
	go p.refreshQueued() // want "long-running goroutine never signals"
	go p.refreshClosed() // want "long-running goroutine never signals"
	go p.refreshBusy()   // want "long-running goroutine never signals"
	return p
}

func (p *provider) Close() {
	p.stop <- true
	close(p.stop)
	p.quit <- struct{}{}
	p.queued <- true
	close(p.closed)
	p.tick <- 1
}

func (p *provider) refresh() {
	for {
		select {
		case <-p.stop:
			return
		case <-p.tick:
		}
	}
}

func (p *provider) refreshQuit() {
	for {
		select {
		case v := <-p.tick:
			_ = v
		case <-p.tick:
			println("tick")
			return
		default:
			return
		case <-(p.quit):
			return
		}
	}
}

// refreshQueued stops on a buffered channel: the send does not wait.
func (p *provider) refreshQueued() {
	for {
		select {
		case <-p.queued:
			return
		}
	}
}

// refreshClosed stops when its channel is closed, which waits for nothing.
func (p *provider) refreshClosed() {
	for {
		select {
		case <-p.closed:
			return
		}
	}
}

// refreshBusy keeps working after the stop value arrives, so the send
// does not wait for it to exit.
func (p *provider) refreshBusy() {
	for {
		select {
		case <-p.stop:
			println("stopping")
			return
		case <-receive(p.tick):
			return
		}
	}
}

func receive(ch chan int) chan int { return ch }
