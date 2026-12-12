package inband

func find(m map[string]int, k string) int {
	v, ok := m[k]
	if !ok {
		return -1 // want "in-band error"
	}
	return v
}

func load(f func() (string, error)) string {
	s, err := f()
	if err != nil {
		return "" // want "in-band error"
	}
	return s
}

func pointer(f func() (*int, error)) *int {
	p, err := f()
	if nil != err {
		return nil // want "in-band error"
	}
	return p
}

func withError(f func() (string, error)) (string, error) {
	s, err := f()
	if err != nil {
		return "", err
	}
	return s, nil
}

func withBool(ok bool) (int, bool) {
	if !ok {
		return -1, false
	}
	return 1, true
}

func noResults() {}

func zero(f func() (int, error)) int {
	n, err := f()
	if err != nil {
		return 0
	}
	return n
}

func nested(err error, ok bool) int {
	if err != nil {
		if !ok {
			return -1 // want "in-band error"
		}
	}
	return 1
}

func other(x int) int {
	if x != 0 {
		return -1
	}
	return 0
}

func negate(b bool, x int) int {
	if !b {
		return -x
	}
	return x
}

func slices(err error) []int {
	if err != nil {
		return nil
	}
	return []int{1}
}

func maps(err error) map[string]int {
	if err != nil {
		return nil
	}
	return map[string]int{}
}

func pointers(err error) (a, b *int) {
	if err != nil {
		return nil, nil // want "in-band error"
	}
	return a, b
}

func mixed(err error) (a []int, b *int) {
	if err != nil {
		return nil, nil // want "in-band error"
	}
	return a, b
}

func floats(err error) float64 {
	if err != nil {
		return -1.0
	}
	return 0
}

func text(err error) string {
	if err != nil {
		return "x"
	}
	return ""
}

func equal(err error) int {
	if err == nil {
		return -1
	}
	return 0
}

func literal(err error) int {
	if err != nil {
		f := func() int { return -1 }
		return f()
	}
	return 0
}

func multi(err error) (int, string) {
	if err != nil {
		return -1, "" // want "in-band error"
	}
	return 0, "x"
}

func receive(ch chan bool, x int) int {
	if <-ch {
		return -1
	}
	if !(x == 1) {
		return -1
	}
	return 0
}

const missing = 5

func flagged(flag bool, err error) int {
	if flag {
		return -1
	}
	if err != nil {
		return missing
	}
	return 0
}

// logger follows the logging convention that Fatal methods exit.
type logger interface {
	Fatal(msg string)
	Info(msg string)
}

// scope logs fatally on failure; the return after it is unreachable and only
// satisfies the compiler.
func scope(log logger, err error) *int {
	if err != nil {
		log.Fatal("invalid options")
		return nil
	}
	return new(int)
}

// logsAndReturns returns nil after a call that does return.
func logsAndReturns(log logger, err error) *int {
	if err != nil {
		log.Info("invalid options")
		return nil // want "in-band error"
	}
	return new(int)
}

// panics returns after a panic.
func panics(err error) *int {
	if err != nil {
		panic(err)
		return nil
	}
	return new(int)
}

// returnsBefore returns before the fatal call.
func returnsBefore(log logger, err error, ok bool) *int {
	if err != nil {
		if ok {
			return nil // want "in-band error"
		}
		log.Fatal("unreachable for ok")
	}
	return new(int)
}

// switches has unreachable returns in case clauses.
func switches(log logger, err error, kind int, ch chan int) *int {
	if err != nil {
		switch kind {
		case 1:
			log.Fatal("stop")
			return nil
		default:
			return nil // want "in-band error"
		}
	}
	if err != nil {
		select {
		case <-ch:
			log.Fatal("stop")
			return nil
		}
	}
	if err != nil {
		var x int
		x++
		return nil // want "in-band error"
	}
	return new(int)
}

// option returns nothing when the caller asks for nothing: inherit is an
// option, not the outcome of a lookup.
func option(inherit bool, value *int) *int {
	if !inherit {
		return nil
	}
	return value
}

// captured checks a local bool from a lookup inside a literal.
func captured(m map[string]*int) func() *int {
	v, ok := m["k"]
	return func() *int {
		if !ok {
			return nil // want "in-band error"
		}
		return v
	}
}

// verification reports a check; its Error says why the check failed.
type verification struct{ Error string }

// inspect reports a failure in the verification it returns, so the nil
// snapshot beside it is not how the caller learns of the error.
func inspect(f func() (*int, error)) (result verification, snapshot *int) {
	snapshot, err := f()
	if err != nil {
		result.Error = "cannot compare: " + err.Error()
		return result, nil
	}
	if err != nil {
		return verification{Error: err.Error()}, nil
	}
	if err != nil {
		if snapshot == nil {
			return result, nil // want "in-band error"
		}
		result.Error = err.Error()
		return result, nil
	}
	return result, snapshot
}

// recordInto stores the error in an element or in something a call
// returned; only a result rooted at the recorded variable passes it out.
func recordInto(f func() (*int, error), at func() *verification) ([]string, *int) {
	reasons := make([]string, 1)
	p, err := f()
	if err != nil {
		reasons[0] = err.Error()
		return reasons, nil
	}
	if err != nil {
		at().Error = err.Error()
		return reasons, nil // want "in-band error"
	}
	if failed(err) != nil {
		return reasons, nil // want "in-band error"
	}
	return reasons, p
}

func failed(err error) error { return err }
