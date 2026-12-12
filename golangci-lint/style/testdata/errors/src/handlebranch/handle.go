package handlebranch

import (
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
)

type Logger struct{}

func (Logger) Error(args ...any) {}

func (Logger) With(args ...any) Logger { return Logger{} }

func work() error { return errors.New("x") }

func both() error {
	err := work()
	if err != nil {
		log.Printf("failed: %v", err) // want `error err is logged and returned; handle it once`
		return err
	}
	return nil
}

func wrapped(l Logger) error {
	if err := work(); err != nil {
		l.Error("failed", err) // want `error err is logged and returned; handle it once`
		return fmt.Errorf("wrap: %w", err)
	}
	return nil
}

func onlyLog() {
	if err := work(); err != nil {
		slog.Error("x", "err", err)
	}
}

func onlyReturn() error {
	if err := work(); err != nil {
		return err
	}
	return nil
}

func otherCall(l Logger) error {
	if err := work(); err != nil {
		l.With(err)
		return err
	}
	return nil
}

func closure() error {
	err := work()
	if err != nil {
		go func() { log.Print(err) }()
		return err
	}
	return nil
}

func closureReturn() {
	err := work()
	if err != nil {
		log.Print(err)
		f := func() error { return err }
		_ = f
	}
}

func eqNil() {
	err := work()
	if err == nil {
		log.Print(err)
		return
	}
}

func notError() *int {
	var p *int
	if p != nil {
		log.Print(p)
		return p
	}
	return nil
}

func notNil() error {
	err := work()
	if err != io.EOF {
		log.Print(err) // want "is logged and returned"
		return err
	}
	return nil
}

func selector(s struct{ err error }) error {
	if s.err != nil {
		log.Print(s.err) // want "is logged and returned"
		return s.err
	}
	return nil
}

func logsOther() error {
	err := work()
	if err != nil {
		log.Print("x")
		return err
	}
	return nil
}

func methodWithoutPackage() error {
	err := work()
	if err != nil {
		_ = err.Error()
		return err
	}
	return nil
}

func funcValue() error {
	f := log.Print
	err := work()
	if err != nil {
		f(err)
		return err
	}
	return nil
}

func notIf() {}

func logClosure() error {
	err := work()
	if err != nil {
		log.Print(func() string { return err.Error() }()) // want "is logged and returned"
		return err
	}
	return nil
}

func respond() (int, error) { return 0, nil }

// responded handles the error by logging it and reporting the failure; the
// error it returns is the report's.
func responded() error {
	err := work()
	if err != nil {
		log.Print(err)
		_, err = respond()
		return err
	}
	return nil
}

// replacedSingle assigns err the error of another call.
func replacedSingle() error {
	err := work()
	if err != nil {
		log.Print(err)
		err = work()
		return err
	}
	return nil
}

// rewrapped wraps the logged error and returns it.
func rewrapped() error {
	err := work()
	if err != nil {
		log.Print(err) // want `error err is logged and returned; handle it once`
		err = fmt.Errorf("wrap: %w", err)
		return err
	}
	return nil
}

// returnedFirst returns err before the log call is reached again.
func returnedFirst(retry bool) error {
	err := work()
	if err != nil {
		if retry {
			return err
		}
		log.Print(err)
		return nil
	}
	return nil
}

// conditionallyReplaced may still return the logged error.
func conditionallyReplaced(retry bool) error {
	err := work()
	if err != nil {
		log.Print(err) // want `error err is logged and returned; handle it once`
		if retry {
			err = work()
		}
		other := 1
		_ = other
		return err
	}
	return nil
}

// replacedBefore assigns err before logging it.
func replacedBefore() error {
	err := work()
	if err != nil {
		err = work()
		log.Print(err) // want `error err is logged and returned; handle it once`
		return err
	}
	return nil
}
