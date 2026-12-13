// Package docsentence holds doc comments to check.
package docsentence

// Good does things.
func Good() {}

// Something else entirely.
func Wrong() {} // want `doc comment should begin with "Wrong"`

// Running is not the name.
func Run() {} // want `doc comment should begin with "Run"`

// Stop, then go.
func Stop() {}

// NoPeriod lacks only its final period, on one line, which formats the same
func NoPeriod() {}

// RunOn has two clauses without periods
// Returns true if godoc joins them
func RunOn() {} // want "doc comment should be full sentences ending in periods: godoc joins its lines into one run-on sentence"

// Wrapped wraps one sentence over two lines and
// ends it with a period.
func Wrapped() {}

// Note is a maintainer's note.
//
// TODO: the second paragraph is not checked
func Note() {}

// Colon introduces a list:
//
//   - one
func Colon() {}

// A Thing is a thing.
type Thing struct{}

// The wrong article target.
type Other struct{} // want `doc comment should begin with "Other"`

// Method does something.
func (Thing) Method() {}

// Bad method doc
// It has a second sentence
func (Thing) Bad() {} // want "doc comment should be full sentences ending in periods: godoc joins its lines into one run-on sentence"

// Wraps wraps one sentence without a final period
// over two lines, which formats the same either way
func (Thing) Wraps() {}

// Group doc for several constants
const (
	GroupA = 1
	GroupB = 2
)

// Grouped constants are documented by the group's doc; go/doc shows the
// comments inside the group as source, so they are not doc comments.
const (
	// Own has its own doc
	Own  = 3
	Lone = 4

	// Memos
	MemoField = "memo" // for workflows
)

var (
	// Section label
	VarA = 1
	VarB = 2
)

// Single is documented.
var Single = 5

func unexported() {}

//go:noinline
func Directive() {}

type hidden struct{}

// whatever
func (hidden) Exported() {}

// Solo group doc lacks a period
// Then a second sentence
const (
	Solo = 6 // want "doc comment should be full sentences ending in periods: godoc joins its lines into one run-on sentence"
)

type (
	// Inner has no period
	// TODO: rename
	Inner  int // want "doc comment should be full sentences ending in periods: godoc joins its lines into one run-on sentence"
	Second int
)

// A
func A() {}

// TasksFilterV1 names the wrong type, as a copy left from the
// first version does.
type TasksFilterV2 struct{} // want `doc comment should begin with "TasksFilterV2"`

// NOTE: DO NOT MODIFY UNLESS ALSO APPLIED TO the other copy.
func Serialize() {} // want `doc comment should begin with "Serialize"`

// Calls reaches the
// Nexus service, a proper noun the package capitalizes mid-sentence
//
// It talks to the Nexus endpoint.
func Calls() {}

// Uses works with a
// Thing, a name the package declares
func Uses() {}

// Speaks to buggy
// SDK implementations, an initialism
func Speaks() {}

// Lists a, b,
// And c after a comma
func Lists() {}

// Ends its first line;
// Then goes on
func Ends() {}

// Labels lowercase
// note: not a label
func Labels() {}
