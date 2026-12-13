package must

import (
	"log"
	"os"
	"regexp"
)

func MustParse(s string) int {
	if s == "" {
		panic("empty")
	}
	return 1
}

func MustQuiet() int { return 1 } // want `MustQuiet is named Must but never stops the program or test on failure`

func mustWrap() int { return MustParse("x") }

func MustRegexp() *regexp.Regexp { return regexp.MustCompile("x") }

func Must() { panic(1) }

func MustExit(s string) {
	if s == "" {
		os.Exit(1)
	}
}

func MustLog(s string) {
	if s == "" {
		log.Fatalf("empty %s", s)
	}
}

func MustLogger(l *log.Logger, s string) {
	if s == "" {
		l.Panicln(s)
	}
}

func MustPrint(s string) { // want `MustPrint is named Must but never stops the program or test on failure`
	log.Println(s)
	_ = os.Getenv(s)
}

func Mustache() {}

func Must_x() {}

var global = MustParse("1")

func init() { _ = MustParse("2") }

type query struct{ clauses []int }

// MustNot adds a must-not clause; the name is the query language's, not the
// Must convention.
func (q *query) MustNot(clause int) *query {
	q.clauses = append(q.clauses, clause)
	return q
}

func (q *query) MustValue() int { return len(q.clauses) } // want `MustValue is named Must but never stops the program or test on failure`

func (q *query) MustPair() (*query, error) { return q, nil } // want `MustPair is named Must but never stops the program or test on failure`

func (q query) MustCopy() *query { return &q } // want `MustCopy is named Must but never stops the program or test on failure`

type result interface{ mustImplementResult() }

type ok struct{}

func (ok) mustImplementResult() {}

func Use() int {
	_ = len("x")
	q := &query{}
	q.MustNot(1)
	var _ result = ok{}
	// Misnamed: they never stop, so calling them anywhere is safe.
	_ = MustQuiet() + q.MustValue()
	// A constant argument takes no input.
	return MustParse("3")
}

type recv struct{}

func (recv) init() {
	MustParse(os.Getenv("N")) // want `call MustParse only at package initialization or in tests`
}

func plain() { Mustache() }

type request struct {
	dedicated bool
	options   []string
}

// mustBeFresh is a predicate, not a Must function.
func (r request) mustBeFresh() bool {
	return r.dedicated || len(r.options) > 0
}

// Pick calls the predicate.
func Pick(r request) string {
	if r.mustBeFresh() {
		return "fresh"
	}
	return "pooled"
}

// mustBeValid returns a value and a bool, which is not a predicate.
func (r request) mustBeValid() (request, bool) { return r, true } // want `mustBeValid is named Must but never stops the program or test on failure`
