package spinloop

import (
	"runtime"
	"sync/atomic"
)

func a(done func() bool, flag *atomic.Bool, raw *int32, ch chan int, waiter interface{ Wait() }) {
	for { // want "spins"
	}
	for !flag.Load() { // want "spins"
	}
	for atomic.LoadInt32(raw) == 0 { // want "spins"
	}
	for len(ch) == 0 { // want "spins"
	}
	for int(*raw) == 0 { // want "spins"
		continue
	}
	for !done() { // want "spins"
		runtime.Gosched()
	}
	for !done() { // want "spins"
		continue
		runtime.Gosched()
	}
	// A condition that does work makes the loop a work loop.
	for done() {
	}
	var failure error
	for failure.Error() == "" {
	}
	for !done() {
		continue
	}
	atomic.StoreInt32(raw, 1)
	for atomic.CompareAndSwapInt32(raw, 0, 1) {
	}
	for <-ch == 0 {
	}
	for !done() {
		work()
	}
	for range 3 {
	}
	for !flag.Load() {
		x := 1
		_ = x
	}
outer:
	for !flag.Load() {
		for !flag.Load() {
			continue outer
		}
	}
	for !flag.Load() {
		<-ch
	}
	for !flag.Load() {
		break
	}
	for !flag.Load() {
		waiter.Wait()
	}
}

func work() {}
