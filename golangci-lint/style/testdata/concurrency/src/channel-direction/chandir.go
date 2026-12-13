package chandir

import "fmt"

func send(ch chan int) { ch <- 1 } // want `ch is only sent on; declare it chan<-`

func closer(ch chan int) { close(ch) } // want `ch is only sent on; declare it chan<-`

func recv(ch chan int) { <-ch } // want `ch is only received from; declare it <-chan`

func ranger(ch chan int) { // want `ch is only received from; declare it <-chan`
	for range ch {
	}
}

func both(ch chan int) {
	ch <- 1
	<-ch
}

func escape(ch chan int) { fmt.Println(ch) }

func lengths(ch chan int) int { return len(ch) + cap(ch) }

func directional(ch <-chan int) { <-ch }

func selectSend(ch chan int) { // want `ch is only sent on; declare it chan<-`
	select {
	case ch <- 1:
	default:
	}
}

func sendValue(ch chan chan int, x chan int) { ch <- x } // want `ch is only sent on; declare it chan<-`

func address(ch chan int) { _ = &ch }

func rangeKey(ch chan int, all []chan int) {
	for _, ch = range all {
	}
}

func unnamed(chan int) {}

func blank(_ chan int) {}

type T struct{}

func (T) method(ch chan int) { ch <- 1 } // want `ch is only sent on; declare it chan<-`

func sendInLen(ch chan int, values []int) int { ch <- len(values); return 0 } // want `ch is only sent on`
