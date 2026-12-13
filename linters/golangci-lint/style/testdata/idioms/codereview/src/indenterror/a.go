package indenterror

// logger follows the logging convention that Fatal methods exit.
type logger interface {
	Fatal(msg string)
	Fatalw(msg string, keysAndValues ...any)
	Info(msg string)
}

func f(g func() error) int {
	if err := g(); err == nil { // want "handle the error first"
		println()
	} else {
		return -1
	}
	if err := g(); err == nil {
		return 1
	}
	if err := g(); nil == err { // want "handle the error first"
		println()
	} else if true {
		return 2
	} else {
		return 3
	}
	if err := g(); err != nil {
		println()
	} else {
		println()
	}
	if x := 1; x == 1 {
		println()
	} else {
		println()
	}
	if true {
		println()
	} else {
		println()
	}
	if g() == nil { // want "handle the error first"
	}
	return 0
}

// tail ends with the normal path inside the if.
func tail(g func() error) {
	err := g()
	if err == nil { // want "handle the error first"
		println()
	}
}

// beforeReturn has only a return after the if.
func beforeReturn(g func() error) error {
	err := g()
	if err == nil { // want "handle the error first"
		println()
	}
	return err
}

// beforeTwo has more than a return after the if.
func beforeTwo(g func() error) error {
	err := g()
	if err == nil {
		println()
	}
	println()
	return err
}

// returnOnly has nothing but a return.
func returnOnly() error {
	return nil
}

// empty has no statements.
func empty() {}

// bestEffort looks something up and goes on either way: there is no error
// to handle and return early from, so the if is an optional step.
func bestEffort(lookup func() (string, error)) string {
	var name string
	if found, err := lookup(); err == nil {
		name = found
	}
	println(name)
	return name
}

// nested ends a block that is neither a function nor a loop body.
func nested(g func() error, ok bool) {
	if ok {
		if err := g(); err == nil {
			println()
		}
	}
	println()
}

func loops(g func() error, items []int) {
	for range items {
		if err := g(); err == nil { // want "handle the error first"
			println()
		}
	}
	for i := 0; i < 1; i++ {
		if err := g(); err == nil { // want "handle the error first"
			println()
		}
	}
	for range items {
		if err := g(); err == nil {
			println()
		}
		println()
	}
}

func literal(g func() error) {
	run := func() {
		if err := g(); err == nil { // want "handle the error first"
			println()
		}
	}
	run()
}

// testCase is a table test's case; its err is the expected error.
type testCase struct{ err error }

func table(cases []testCase, errs []error, check func(bool)) {
	for _, tc := range cases {
		if tc.err == nil {
			check(true)
		} else {
			check(false)
		}
	}
	for index := range errs {
		if errs[index] == nil {
			check(true)
		} else {
			check(false)
		}
	}
	for _, err := range errs {
		if (err) == nil { // want "handle the error first"
			check(true)
		} else {
			check(false)
		}
	}
}

func fatal(g func() error, log logger) {
	func() {
		if err := g(); err == nil {
			log.Fatal("stop")
		}
	}()
	func() {
		if err := g(); err == nil {
			log.Fatalw("stop", "key", 1)
		}
	}()
	func() {
		if err := g(); err == nil { // want "handle the error first"
			log.Info("go on")
		}
	}()
}

func fatalFunc(g func() error) {
	Fatal := func(string) {}
	if err := g(); err == nil { // want "handle the error first"
		Fatal("not a method")
	}
}

func emptyBody(g func() error) {
	if err := g(); err == nil { // want "handle the error first"
	}
}

// returnsEarly ends its if with a return, so the normal path is not
// indented.
func returnsEarly(g func() error) int {
	if err := g(); err == nil {
		return 1
	}
	return 0
}

// Fatal is a function, not a logging method, and returns.
func Fatal(string) {}

func fatalPackageFunc(g func() error) {
	if err := g(); err == nil { // want "handle the error first"
		Fatal("returns")
	}
}

// result holds a value and an error together, as a ready future does.
type result struct {
	value int
	err   error
}

func newResult(value int, err error) *result { return &result{value: value, err: err} }

// carried puts the error and the value into one result: both paths end in
// the same return, so there is no error to handle first.
func carried(g func() (int, error)) *result {
	n, err := g()
	value := 0
	if err == nil {
		value = n
	}
	return newResult(value, err)
}

// carriedBeside returns the error as a result of its own beside an
// unrelated value: handling it first is a plain return.
func carriedBeside(g func() (int, error), other error) (*result, error) {
	n, err := g()
	value := 0
	if err == nil { // want "handle the error first"
		value = n
	}
	return newResult(value, other), err
}

// carriedCall compares a call result, which no return can carry.
func carriedCall(g func() error) *result {
	value := 0
	if g() == nil { // want "handle the error first"
		value = 1
	}
	return newResult(value, nil)
}

// deferredHook acts once the function has succeeded: the literal observes
// the named result the function returned and has no error of its own.
func deferredHook(g func() error) (retErr error) {
	defer func() {
		if retErr == nil {
			println("done")
		}
	}()
	return g()
}

// ownResult compares a literal's own named result at its end.
func ownResult(g func() error) {
	run := func() (err error) {
		err = g()
		if err == nil { // want "handle the error first"
			println()
		}
		return
	}
	_ = run()
}

// capturedLocal compares a captured local that is no function's result.
func capturedLocal(g func() error) {
	err := g()
	func() {
		if err == nil { // want "handle the error first"
			println()
		}
	}()
}

func timedOut(error) bool { return false }

// classify sorts an outcome into three peer cases that all rejoin.
func classify(err error) {
	if err == nil {
		println("success")
	} else if timedOut(err) {
		println("timeout")
	} else {
		println("failure")
	}
}

// classifyLast rejoins only in the final else.
func classifyLast(err error) int {
	if err == nil {
		println("success")
	} else if timedOut(err) {
		return 1
	} else {
		println("failure")
	}
	return 0
}

// classifyOpen has no final else, so a non-nil error that is not a timeout
// rejoins.
func classifyOpen(err error) int {
	if err == nil {
		println("success")
	} else if timedOut(err) {
		return 1
	}
	return 0
}

// earlyReturns ends every error branch, so each can be an early return.
func earlyReturns(err error) int {
	if err == nil { // want "handle the error first"
		println("success")
	} else if timedOut(err) {
		return 1
	} else if err.Error() == "" {
		return 2
	} else {
		return 3
	}
	return 0
}

// event records an outcome.
type event struct{ outcome string }

// emit records the error as data in both branches, which rejoin at the
// emit: the error branch cannot return early without skipping it.
func emit(e *event, err error) {
	if err == nil {
		e.outcome = "succeeded"
	} else {
		e.outcome = "failed: " + err.Error()
	}
	println(e.outcome)
}

// emitLast ends the function with the if, so the error branch can return
// early and the normal path can follow unindented.
func emitLast(e *event, err error) {
	if err == nil { // want "handle the error first"
		e.outcome = "succeeded"
	} else {
		e.outcome = "failed: " + err.Error()
	}
}

// emitOrStop stops on the error, so the code after the if is the normal
// path and the error can be handled first.
func emitOrStop(e *event, err error) {
	if err == nil { // want "handle the error first"
		e.outcome = "succeeded"
	} else {
		return
	}
	println(e.outcome)
}
