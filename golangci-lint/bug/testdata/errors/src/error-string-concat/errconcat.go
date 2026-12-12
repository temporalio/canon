package errconcat

import (
	"errors"
	"fmt"
)

type myErr struct{}

func (myErr) Error() string { return "mine" }

type notErr struct{}

func (notErr) Error() int { return 1 }

func newInternal(message string) *myErr { return &myErr{} }

// newUnavailable builds a message-only API error, which cannot hold a cause.
func newUnavailable(message string) error { return &myErr{} }

func newWithCauses(message string, causes ...error) error { return errors.Join(causes...) }

func a(err error) error {
	s := "failed: " + err.Error()                    // want `building an error from err.Error\(\)`
	s += err.Error()                                 // want `building an error from err.Error\(\)`
	_ = errors.New(err.Error())                      // want `building an error from err.Error\(\)`
	_ = fmt.Errorf("x: %s", err.Error())             // want `building an error from err.Error\(\)`
	_ = errors.New(fmt.Sprintf("%s", (err.Error()))) // want `building an error from err.Error\(\)`
	_ = newInternal("x: " + fmt.Sprintf("%s", err.Error()))
	_ = newUnavailable(err.Error())
	_ = newWithCauses(err.Error()) // want `building an error from err.Error\(\)`
	_ = newWithCauses(err.Error(), err)
	_ = fmt.Sprintf("%s", err.Error())
	_ = fmt.Sprint(err.Error())
	_ = len(err.Error())
	_ = []string{err.Error()}
	n := err.Error()
	_ = n
	_ = err.Error() == "x"
	var mine myErr
	_ = errors.New(mine.Error() + "") // want `building an error from mine.Error\(\)`
	_ = mine.Error() + ""
	_ = notErr{}.Error() + 1
	describe := err.Error
	_ = describe() + ""
	return errors.New(s)
}

// Strings built from an error for other purposes keep the text only.
func messages(err error, warnings []string, logEvent func(string)) []string {
	logEvent(fmt.Sprintf("failed: %v", err.Error()))
	warnings = append(warnings, "failed: "+err.Error())
	text := "failed: " + err.Error()
	logEvent(text)
	var note string
	note += err.Error()
	logEvent(note)
	_ = []byte(err.Error())
	_, _ = parse("x" + err.Error())
	var declared = "x: " + err.Error() // want `building an error from err.Error\(\)`
	_ = errors.New(declared)
	return warnings
}

var global = errors.New("x").Error() + "y"

type wrapped struct{ err error }

func (w wrapped) Error() string { return "wrapped: " + w.err.Error() }

func parse(text string) (int, error) { return len(text), nil }

func newApplicationError(message, kind string, cause error) error { return cause }

// A constructor that is also given the error keeps it in the chain.
func keepsCause(err, other error) error {
	_ = newApplicationError(err.Error(), "InvalidArgument", err)
	_ = newApplicationError(err.Error(), "InvalidArgument", (err))
	message := "x: " + err.Error()
	_ = newApplicationError(message, "InvalidArgument", err)
	_ = newApplicationError(err.Error(), "InvalidArgument", nil) // want `building an error from err.Error\(\)`
	return newApplicationError(err.Error(), "InvalidArgument", other)
}

func newDestinationDown(message string, cause error) error { return cause }

func newTagged(message string, cause error, tags ...string) error { return cause }

// A constructor whose one cause is another error the code chose cannot keep
// a second without changing that cause.
func causeTaken(callErr, saveErr error) error {
	_ = newTagged(callErr.Error(), nil, "a", "b") // want `building an error from callErr.Error\(\)`
	_ = newTagged(callErr.Error(), saveErr, "a", "b")
	return newDestinationDown(callErr.Error(), saveErr)
}

type multiErr struct{ parts []error }

func (m *multiErr) Error() string { return "multi" }

func (m *multiErr) Parts() []error { return m.parts }

func newMulti(message string, parts []error) error { return &multiErr{parts: parts} }

// Rebuilding an error from its own parts, with one changed, keeps them.
func rebuilt(err *multiErr, other error) error {
	_ = newMulti(err.Error(), []error{err.Parts()[0], newUnavailable(err.Parts()[1].Error())})
	_ = newMulti(err.Error(), err.Parts())
	_ = newMulti(err.Error(), []error{other})                 // want `building an error from err.Error\(\)`
	_ = newWithCauses(err.Error(), errors.New(err.Error()))   // want `building an error from err.Error\(\)` `building an error from err.Error\(\)`
	return newApplicationError(err.Error(), err.Error(), nil) // want `building an error from err.Error\(\)` `building an error from err.Error\(\)`
}
