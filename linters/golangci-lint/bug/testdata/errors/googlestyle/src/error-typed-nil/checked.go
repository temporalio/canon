package typednil

import (
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// required asserts with require.True that the type assertion found an
// error: the function returns it only when it is not nil.
func required(t any, err error) *MyErr {
	found, ok := err.(*MyErr)
	require.True(t, ok)
	return found
}

func requiredMethod(r *require.Assertions, err error) *MyErr {
	found, ok := err.(*MyErr)
	r.True(ok)
	return found
}

func ifNotOK(err error) *MyErr {
	found, ok := err.(*MyErr)
	if !ok {
		return &MyErr{}
	}
	return found
}

func panics(err error) *MyErr {
	found, ok := err.(*MyErr)
	if !(ok) {
		panic("not mine")
	}
	return found
}

func exits(err error) *MyErr {
	found, ok := err.(*MyErr)
	if !ok {
		os.Exit(1)
	}
	return found
}

func logs(err error) *MyErr {
	found, ok := err.(*MyErr)
	if !ok {
		log.Fatal("not mine")
	}
	return found
}

func useChecked(t any, r *require.Assertions, err error) error {
	switch {
	case err == nil:
		return required(t, err)
	case t == nil:
		return requiredMethod(r, err)
	case r == nil:
		return ifNotOK(err)
	case err != nil:
		return panics(err)
	}
	if t != nil {
		return exits(err)
	}
	return logs(err)
}

// unchecked asserts nothing that stops: each return may be a nil
// pointer.
func unchecked(t *testing.T, err error, done chan struct{}, cleanup func()) error {
	found, ok := err.(*MyErr)
	<-done
	cleanup()
	if !ok {
		t.Errorf("not mine")
	}
	if !ok {
		<-done
	}
	if t == nil {
		return found // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	other, okOther := err.(*MyErr)
	require.True(t, !okOther)
	if err == nil {
		return other // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	third, okThird := err.(*MyErr)
	require.True(t, ok)
	_ = okThird
	if t != nil {
		return third // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	fourth, okFourth := err.(*MyErr)
	if !okFourth {
		_ = 1
	}
	if err != nil {
		return fourth // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
	}
	fifth, okFifth := err.(*MyErr)
	if !okFifth {
	}
	if okFifth {
		return fifth
	}
	t.Fatal()
	sixth := err.(*MyErr)
	require.True(t, ok)
	return sixth // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

// stopped stops the test with Fatal when the assertion fails.
func stopped(t *testing.T, err error) error {
	found, ok := err.(*MyErr)
	if !ok {
		t.Fatal("not mine")
	}
	return found
}

// recursive returns its own call's result.
func recursive(n int) *MyErr {
	if n == 0 {
		return &MyErr{}
	}
	again := recursive(n - 1)
	return again
}

func useRecursive() error {
	return recursive(1) // want `a nil \*error-typed-nil.MyErr returned as an error is not a nil error`
}

// lookup returns a variable it checks against nil before returning.
func lookup(errs map[string]*MyErr, key string) *MyErr {
	defer func() { _ = recover() }()
	found := errs[key]
	if found == nil {
		return &MyErr{}
	}
	return found
}

func useLookup(errs map[string]*MyErr) error { return lookup(errs, "x") }
