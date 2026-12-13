package synchronous

func poll(n int) error { return nil }

// Poll is the synchronous function callers can use themselves.
func Poll() error { return nil }

type gate struct{}

func (gate) intercept() error { return nil }

// pollAsync only runs poll in a goroutine for its caller.
func pollAsync(n int) <-chan error {
	result := make(chan error, 1)
	go func() {
		result <- poll(n)
	}()
	return result
}

// interceptAsync runs a method.
func interceptAsync(g gate) <-chan error {
	result := make(chan error, 1)
	go func() { result <- g.intercept() }()
	return result
}

// PollAsync wraps the exported Poll.
func PollAsync() <-chan error {
	result := make(chan error, 2)
	go func() { result <- Poll() }()
	return result
}

// PollHidden wraps poll, which its callers cannot call.
func PollHidden() <-chan error { // want "PollHidden returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() { result <- poll(1) }()
	return result
}

// unbuffered blocks its goroutine until the caller receives.
func unbuffered() <-chan error { // want "unbuffered returns a channel and starts a goroutine"
	result := make(chan error)
	go func() { result <- poll(1) }()
	return result
}

// zero has no room for the send either.
func zero() <-chan error { // want "zero returns a channel and starts a goroutine"
	result := make(chan error, 0)
	go func() { result <- poll(1) }()
	return result
}

// sized has a buffer of a size known only at run time.
func sized(n int) <-chan error { // want "sized returns a channel and starts a goroutine"
	result := make(chan error, n)
	go func() { result <- poll(1) }()
	return result
}

// looped sends more than once.
func looped() <-chan error { // want "looped returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() {
		result <- poll(1)
		result <- poll(2)
	}()
	return result
}

// other sends to another channel.
func other() <-chan error { // want "other returns a channel and starts a goroutine"
	result, spare := make(chan error, 1), make(chan error, 1)
	_ = spare
	go func() { result <- poll(1) }()
	return result
}

var errs = make(chan error, 1)

// elsewhere sends to a channel it did not make.
func elsewhere() <-chan error { // want "elsewhere returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() { errs <- poll(1) }()
	return result
}

// value sends a value, not a call's result.
func value() <-chan error { // want "value returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() { result <- nil }()
	return result
}

// dynamic calls a function value.
func dynamic(f func() error) <-chan error { // want "dynamic returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() { result <- f() }()
	return result
}

// named starts a function by name, not a literal.
func named() <-chan error { // want "named returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go send(result)
	return result
}

func send(result chan error) { result <- nil }

// returnsOther returns a different channel.
func returnsOther() <-chan error { // want "returnsOther returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() { result <- poll(1) }()
	return errs
}

// statement does something else in its goroutine.
func statement() <-chan error { // want "statement returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() { close(result) }()
	return result
}

// declared declares its channel with var.
func declared() (result chan error) { // want "declared returns a channel and starts a goroutine"
	result = make(chan error, 1)
	go func() { result <- poll(1) }()
	return
}

// longer does more before it returns.
func longer() <-chan error { // want "longer returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() { result <- poll(1) }()
	_ = poll(2)
	return result
}

// shapes have their statements in another order.
func shapes() <-chan error { // want "shapes returns a channel and starts a goroutine"
	go func() {}()
	result := make(chan error, 1)
	return result
}

func pair() (<-chan error, int) { // want "pair returns a channel and starts a goroutine"
	result := make(chan error, 1)
	go func() { result <- poll(1) }()
	return result, 0
}

func conv() <-chan error { // want "conv returns a channel and starts a goroutine"
	result := (make(chan error, 1))
	go func() { result <- poll(1) }()
	return result
}
