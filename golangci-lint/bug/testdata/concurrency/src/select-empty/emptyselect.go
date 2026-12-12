package emptyselect

func a() {
	select {} // want "blocks forever"
}

func b(ch chan int, done func() bool) {
	for {
		select { // want "busy-waits"
		case <-ch:
		default:
		}
	}
	for !done() {
		select { // want "busy-waits"
		case <-ch:
		default:
		}
	}
}

func c(ch chan int) {
	select {
	case <-ch:
	default:
	}
	for range ch {
		select {
		case <-ch:
		default:
		}
	}
	for {
		select {
		case <-ch:
		default:
			work()
		}
	}
}

// A non-blocking check before a blocking select does not spin.
func priority(stop, tasks chan int) {
	for {
		select {
		case <-stop:
			return
		default:
		}
		select {
		case <-stop:
			return
		case <-tasks:
		}
	}
}

func nested(ch chan int) {
	for {
		{
			select {
			case <-ch:
			default:
			}
		}
		switch {
		case len(ch) > 0:
			select {
			case <-ch:
			default:
			}
		}
		func() {
			select {
			case <-ch:
			default:
			}
		}()
	}
}

func work() {}
