package sends

// A channel made buffered in another file of the package, and handed on
// through a variable, is buffered; one handed on from an unbuffered make,
// or through variables assigned in a cycle, is not.
func serve(requests chan *request) {
	var first, second chan int
	first = second
	second = first
	go func() {
		request := <-requests
		request.respChan <- 1
		request.errChan <- nil // want `goroutine sends on a channel that may be unbuffered`
		first <- 1             // want `goroutine sends on a channel that may be unbuffered`
	}()
}
