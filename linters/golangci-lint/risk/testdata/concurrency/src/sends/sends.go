package sends

import "context"

func produce(ctx context.Context, external chan int) {
	unbuffered := make(chan int)
	buffered := make(chan int, 1)
	zero := make(chan int, 0)
	var declared = make(chan int, 2)
	var plain chan int
	size := 4
	dynamic := make(chan int, size)
	a, b := make(chan int), 1
	_ = b
	go func() {
		unbuffered <- 1 // want `goroutine sends on a channel that may be unbuffered without selecting on ctx.Done\(\)`
		buffered <- 1
		zero <- 1 // want `goroutine sends on a channel that may be unbuffered`
		declared <- 1
		plain <- 1    // want `goroutine sends on a channel that may be unbuffered`
		external <- 1 // want `goroutine sends on a channel that may be unbuffered`
		dynamic <- 1
		a <- 1 // want `goroutine sends on a channel that may be unbuffered`
		(buffered) <- 1
		select {
		case unbuffered <- 2:
		case <-ctx.Done():
		}
		select {
		case unbuffered <- 3:
		default:
		}
		select {
		case unbuffered <- 4: // want `goroutine sends on a channel that may be unbuffered`
		}
		channels := []chan int{buffered}
		channels[0] <- 5 // want `goroutine sends on a channel that may be unbuffered`
	}()
	go produce(ctx, external)
	unbuffered <- 6
}

type queue struct {
	errs     chan error
	results  chan int
	mixed    chan int
	requests chan int
}

func fields(q *queue, queues []*queue, other chan int) {
	q.errs = make(chan error, 1)
	built := &queue{results: make(chan int, 2), mixed: make(chan int, 1), requests: other}
	q.mixed = make(chan int)
	for _, each := range queues {
		go func() {
			each.errs <- nil
			built.results <- 1
			built.mixed <- 1    // want `goroutine sends on a channel that may be unbuffered`
			built.requests <- 1 // want `goroutine sends on a channel that may be unbuffered`
		}()
	}
}

func values(other chan int) {
	reassigned := make(chan int, 1)
	reassigned = other
	counts := map[string]int{"a": 1}
	_ = counts
	picked := pick(other, 1)
	go func() {
		picked <- 1     // want `goroutine sends on a channel that may be unbuffered`
		reassigned <- 1 // want `goroutine sends on a channel that may be unbuffered`
		get() <- 1      // want `goroutine sends on a channel that may be unbuffered`
	}()
}

func get() chan int { return nil }


func pick(ch chan int, n int) chan int { return ch }
