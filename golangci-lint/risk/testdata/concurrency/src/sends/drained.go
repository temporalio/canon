package sends

import "time"

// The function that starts each goroutine receives what it sends on every
// path, so no send can block forever.

func work() {}

func received() {
	done := make(chan struct{})
	go func() {
		work()
		done <- struct{}{}
	}()
	<-done
}

func pollThenWait(fail func()) {
	done := make(chan struct{})
	go func() {
		work()
		done <- struct{}{}
	}()
	time.Sleep(time.Millisecond)
	select {
	case <-done:
		fail()
		return
	default:
	}
	<-done
}

func receivedInto() int {
	var results = make(chan int)
	go func() { results <- 1 }()
	select {
	case n := <-results:
		return n
	}
}

func receivedInExpression() int {
	results := make(chan int)
	go func() { (results) <- 1 }()
	return 1 + <-results
}

func receivedEachIteration() {
	for range 3 {
		done := make(chan int)
		go func() { done <- 1 }()
		_ = <-done == 1 && true
	}
}

func receivedAfterBranch(ok bool) {
	done := make(chan int)
	go func() { done <- 1 }()
	if ok {
		work()
	}
	<-done
}

func startedInLiteral() {
	run := func() {
		done := make(chan int)
		go func() { done <- 1 }()
		<-done
	}
	run()
}

// Each of these may leave the goroutine blocked on its send.

func earlyReturn(stop bool) {
	done := make(chan struct{})
	go func() {
		done <- struct{}{} // want `goroutine sends on a channel that may be unbuffered`
	}()
	if stop {
		return
	}
	<-done
}

func panics(stop bool) {
	done := make(chan struct{})
	go func() {
		done <- struct{}{} // want `goroutine sends on a channel that may be unbuffered`
	}()
	if stop {
		panic("stop")
	}
	<-done
}

func otherCase(other chan int) {
	done := make(chan int)
	go func() {
		done <- 1 // want `goroutine sends on a channel that may be unbuffered`
	}()
	select {
	case <-other:
	case other <- 1:
	case <-done:
	}
}

func conditional(ok bool) {
	done := make(chan int)
	go func() {
		done <- 1 // want `goroutine sends on a channel that may be unbuffered`
	}()
	if ok && <-done == 1 {
		work()
	}
	defer func() { <-done }()
}

func startedInLoop() {
	done := make(chan int)
	for range 3 {
		go func() {
			done <- 1 // want `goroutine sends on a channel that may be unbuffered`
		}()
	}
	<-done
}

func sendsRepeatedly(ok bool) {
	looped, nested, jumped := make(chan int), make(chan int), make(chan int)
	go func() {
		for range 2 {
			looped <- 1 // want `goroutine sends on a channel that may be unbuffered`
		}
		func() {
			nested <- 1 // want `goroutine sends on a channel that may be unbuffered`
		}()
	again:
		jumped <- 1 // want `goroutine sends on a channel that may be unbuffered`
		if ok {
			goto again
		}
	}()
	<-looped
	<-nested
	<-jumped
}

func consume(chan int) {}

func otherUses(values chan int, n int) {
	passed, closed, twice, carried := make(chan int), make(chan int), make(chan int), make(chan chan int)
	var nilChannel chan int
	var assigned chan int = values
	made, size := make(chan int), n
	go func() {
		passed <- 1     // want `goroutine sends on a channel that may be unbuffered`
		closed <- 1     // want `goroutine sends on a channel that may be unbuffered`
		twice <- 1      // want `goroutine sends on a channel that may be unbuffered`
		carried <- made // carried is drained; made is sent on, so not
		nilChannel <- 1 // want `goroutine sends on a channel that may be unbuffered`
		assigned <- 1   // want `goroutine sends on a channel that may be unbuffered`
		values <- size  // want `goroutine sends on a channel that may be unbuffered`
		made <- 1       // want `goroutine sends on a channel that may be unbuffered`
	}()
	consume(passed)
	close(closed)
	twice <- 2
	<-passed
	<-closed
	<-twice
	<-carried
	<-nilChannel
	<-assigned
	<-values
	<-made
}
