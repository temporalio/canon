package wraperrors

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"

	pkgerrors "github.com/pkg/errors"

	"wrapdep"
)

func local() error { return nil }

func g(err error) error {
	if err != nil {
		return err
	}
	return nil
}

func f() (int, error) {
	if _, err := os.Open("x"); err != nil {
		_ = 1
		return 0, err // want "error from os.Open returned without context; wrap it"
	}
	n, err := strconv.Atoi("1")
	if err != nil {
		return 0, err // want "error from strconv.Atoi returned without context"
	}
	if err := local(); err != nil {
		return 0, err
	}
	file, err := os.Open("y")
	if err != nil {
		return 0, fmt.Errorf("open: %w", err)
	}
	_ = file
	if err != nil {
		return 0, err
	}
	var e error
	if e != nil {
		return 0, e
	}
	if n > 0 {
	}
	if n != 0 {
	}
	if local() != nil {
	}
	x, y := 1, 2
	if err != nil {
		return x, err
	}
	other, err2 := strconv.Atoi("3")
	if err != nil {
		return other + y, err2
	}
	count, err3 := strconv.Atoi("4")
	if err != nil {
		return count, err
	}
	_ = err3
	call := func() error { return nil }
	if err := call(); err != nil {
		return 0, err
	}
	if err := error(nil); err != nil {
		return 0, err
	}
	if err := wrapdep.NewNotFound("x"); err != nil {
		return 0, err // want "error from wrapdep.NewNotFound returned without context"
	}
	return n, nil
}

// constructors returns errors from functions that construct or wrap them,
// which wrapcheck ignores by default.
func constructors(cause error) error {
	if err := fmt.Errorf("x"); err != nil {
		return err
	}
	if err := errors.New("x"); err != nil {
		return err
	}
	if err := errors.Unwrap(cause); err != nil {
		return err
	}
	if err := errors.Join(cause); err != nil {
		return err
	}
	if err := pkgerrors.Wrap(cause, "x"); err != nil {
		return err
	}
	if err := pkgerrors.WithStack(cause); err != nil {
		return err
	}
	return nil
}

// logger is a logger type of the package; its Fatal and Panic do not return.
type logger struct{}

func (logger) Fatal(string, ...any) {}
func (logger) Panic(string, ...any) {}
func (logger) Error(string, ...any) {}

// ended returns after calls that do not return, which never runs.
func ended(log logger) error {
	if _, err := os.Open("a"); err != nil {
		log.Fatal("cannot open", err)
		return err
	}
	if _, err := os.Open("b"); err != nil {
		log.Panic("cannot open", err)
		return err
	}
	if _, err := os.Open("c"); err != nil {
		os.Exit(1)
		return err
	}
	if _, err := os.Open("d"); err != nil {
		runtime.Goexit()
		return err
	}
	if _, err := os.Open("e"); err != nil {
		panic(err)
		return err
	}
	if _, err := os.Open("f"); err != nil {
		log.Error("cannot open", err)
		return err // want "error from os.Open returned without context"
	}
	if _, err := os.Open("g"); err != nil {
		println(err)
		<-make(chan int)
		func() {}()
		return err // want "error from os.Open returned without context"
	}
	return nil
}
