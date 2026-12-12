package panicwithlogger

import "fmt"

// Logger can stop on a broken invariant with Fatal or DPanic.
type Logger struct{}

func (*Logger) Fatal(string) {}

func (Logger) DPanic(string) {}

// FatalLogger has only Fatal.
type FatalLogger interface{ Fatal(string) }

// DPanicLogger has only DPanic.
type DPanicLogger interface{ DPanic(string) }

// WorkflowLogger, like a Temporal workflow's logger, has no Fatal or DPanic:
// panic is the only way to stop, as the README says for no logger.
type WorkflowLogger interface {
	Info(string)
	Error(string)
}

// FieldLogger has a field, not a method, called Fatal.
type FieldLogger struct{ Fatal func(string) }

func onlyFatal(l FatalLogger) {
	panic("x") // want "use the logger instead of panic"
}

func onlyDPanic(l DPanicLogger) {
	panic("x") // want "use the logger instead of panic"
}

func workflow(l WorkflowLogger) { panic("x") }

func fieldFatal(l FieldLogger) { panic("x") }

type workflowState struct {
	logger WorkflowLogger
}

func (s *workflowState) decode() { panic("could not decode") }

type withField struct {
	count int
	log   *Logger
}

func (w *withField) m() {
	panic("x") // want "use the logger instead of panic"
}

func g(n int, l Logger) {
	panic("x") // want "use the logger instead of panic"
}

func h() { panic("x") }

type noLogger struct{ n int }

func (n noLogger) m() { panic("x") }

func i(l Logger) {
	defer func() { _ = recover() }()
	fmt.Println()
}

func shadow(l Logger) {
	panic := func(string) {}
	panic("x")
}

// rethrow propagates a panic it recovered after cleaning up.
func rethrow(l Logger) {
	defer func() {
		if rec := recover(); rec != nil {
			panic(rec)
		}
	}()
	defer func() {
		panic(recover())
	}()
	defer func() {
		var rec any
		rec = recover()
		panic((rec))
	}()
}

func notRecovered(l Logger) {
	err := fmt.Errorf("x")
	panic(err) // want "use the logger instead of panic"
}

func blankRecover(l Logger, values []any) {
	_ = recover()
	x, y := 1, 2
	_, _ = x, y
	a, b := pair()
	_, _ = a, b
	panic(values[0]) // want "use the logger instead of panic"
}

func pair() (int, int) { return 1, 2 }

func otherCall(l Logger) {
	panic(fmt.Sprint(recoverLike())) // want "use the logger instead of panic"
}

func recoverLike() any { return nil }

func twoArgs(l Logger) {
	var f func(...any)
	f(recover(), 1)
	panic(fmt.Sprint(1, 2)) // want "use the logger instead of panic"
}

func calledValue(l Logger, fs []func()) {
	fs[0]()
	panic("x") // want "use the logger instead of panic"
}
