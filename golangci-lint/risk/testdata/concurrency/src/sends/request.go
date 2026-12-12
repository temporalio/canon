package sends

// request carries a response channel that newRequest, in this file, makes
// buffered through a local variable.
type request struct {
	respChan chan<- int
	errChan  chan<- error
}

func newRequest() (*request, <-chan int) {
	respChan := make(chan int, 1)
	errChan := make(chan error)
	return &request{respChan: respChan, errChan: errChan}, respChan
}
