package selects

import (
	"context"
	"time"
)

type fake struct{ C chan int }

func (fake) Done() chan int { return nil }

func wait(ctx context.Context, ch chan int, f fake) {
	select { // want `select can block forever: add a case for <-ctx.Done\(\)`
	case <-ch:
	}
	select {
	case <-ch:
	case <-ctx.Done():
	}
	select {
	case value := <-ch:
		_ = value
	case _, ok := <-ctx.Done():
		_ = ok
	}
	select {
	case ch <- 1:
	default:
	}
	select { // want `select can block forever`
	case <-f.Done():
	case ch <- 1:
	}
	select {
	case <-wrap(ctx):
	}
	select {
	case <-ticker():
	}
	select {}
	select {
	case <-ch:
	case <-time.After(time.Second):
	}
	timer := time.NewTimer(time.Second)
	select {
	case <-ch:
	case <-timer.C:
	}
	ticker := time.NewTicker(time.Second)
	select {
	case value := <-ch:
		_ = value
	case now := <-ticker.C:
		_ = now
	}
	select {
	case <-ch:
	case <-(time.Tick(time.Second)):
	}
	select { // want `select can block forever`
	case <-ch:
	case <-f.C:
	}
	shutdown := make(chan struct{})
	go close(shutdown)
	select {
	case <-ch:
	case <-shutdown:
	}
}

func ticker() <-chan struct{} { return nil }

func wrap(ctx context.Context) <-chan struct{} { return ctx.Done() }

var packageDone = context.Background().Done()

// A local variable holding ctx.Done() is the context's channel.
func aliases(ctx context.Context, ch chan int, other <-chan struct{}) {
	done := ctx.Done()
	select {
	case <-done:
	case <-ch:
	}
	select {
	case <-(ctx.Done()):
	}
	mixed := ctx.Done()
	mixed = other
	select {
	case <-mixed:
	}
	select {
	case <-packageDone:
	}
	select {
	case <-other:
	}
}

// clock is an injected time source whose timers deliver on a channel of
// time.Time.
type clock interface {
	NewTimer(d time.Duration) (<-chan time.Time, func())
}

// pool has a shutdown channel its Stop method closes, and a notification
// channel it sends on.
type pool struct {
	stopCh   chan struct{}
	notifyCh chan struct{}
	work     chan func()
	clock    clock
	stamps   chan time.Time
}

func (p *pool) Stop() { close(p.stopCh) }

func (p *pool) Notify() {
	select {
	case p.notifyCh <- struct{}{}:
	default:
	}
}

// Signals and timers other than ctx.Done() and package time bound the wait.
func (p *pool) run(shutdownCh chan struct{}, interrupt <-chan struct{}) {
	select {
	case <-p.stopCh:
	case f := <-p.work:
		f()
	}
	select {
	case <-shutdownCh:
	case f := <-p.work:
		f()
	}
	select {
	case <-interrupt:
	case f := <-p.work:
		f()
	}
	timerC, stop := p.clock.NewTimer(time.Second)
	defer stop()
	select {
	case <-timerC:
	case f := <-p.work:
		f()
	}
	select {
	case <-p.stamps:
	case f := <-p.work:
		f()
	}
	select { // want `select can block forever`
	case <-p.notifyCh:
	case f := <-p.work:
		f()
	}
	select { // want `select can block forever`
	case p.notifyCh <- struct{}{}:
	case p.work <- nil:
	}
}

// notifier has a shutdown channel of bool that its Stop method closes and
// never sends on, a results channel it both sends on and closes, and an
// events channel it never closes.
type notifier struct {
	closeChan chan bool
	results   chan bool
	events    chan int
}

func (n *notifier) Stop() {
	close(n.closeChan)
	n.results <- true
	close(n.results)
	close(make(chan int))
}

// A closed channel of any element type that is never sent on is a shutdown
// signal; one the package also sends on, or never closes, carries values.
func (n *notifier) dequeue() {
	select {
	case event := <-n.events:
		_ = event
	case <-n.closeChan:
	}
	select { // want `select can block forever`
	case event := <-n.events:
		_ = event
	case <-n.results:
	}
	select { // want `select can block forever`
	case event := <-n.events:
		_ = event
	}
}
