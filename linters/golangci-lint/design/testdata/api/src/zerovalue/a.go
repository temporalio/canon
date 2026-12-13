package zerovalue

import "strings"

type Cache struct{ items map[string]int }

type Buffer struct{}

type hidden struct{}

type ID int

func NewCache() *Cache { return &Cache{items: map[string]int{}} } // want "NewCache takes no arguments; make the zero value of Cache useful instead"

func NewBuffer(size int) *Buffer { return nil }

func NewHidden() *hidden { return nil }

func NewID() ID { return 0 }

func NewNothing() {}

func NewOther() *Cache { return nil }

func (c *Cache) NewCache() *Cache { return c }

func NewString() string { return "" }

func NewBuilder() *strings.Builder { return nil }

// Constructors that return the zero value show it is already useful.
type Empty struct{ es bool }

type Fresh struct{}

type Plain struct{}

func NewEmpty() *Empty { return &Empty{} }

func NewFresh() *Fresh { return new(Fresh) }

func NewPlain() Plain { return Plain{} }

type Set struct{ es bool }

func NewSet() *Set { return &Set{es: true} } // want "NewSet takes no arguments"

type Unset struct{ es bool }

func NewUnset() *Unset { return &Unset{es: (false)} }

type Two struct{}

func NewTwo() *Two { // want "NewTwo takes no arguments"
	two := &Two{}
	return two
}

type Made struct{}

func make2() *Made { return nil }

func NewMade() *Made { return make2() } // want "NewMade takes no arguments"

type Pair struct{}

func NewPair() (*Pair, error) { return &Pair{}, nil } // want "NewPair takes no arguments"

type Panics struct{}

func NewPanics() *Panics { panic("no") } // want "NewPanics takes no arguments"

type Lit struct{}

func NewLit() *Lit { return (&Lit{}) } // want "NewLit takes no arguments"

type Neg struct{ n int }

func NewNeg() Neg { return Neg{n: -1} } // want "NewNeg takes no arguments"

type Call struct{}

func NewCall() *Call { return (func() *Call)(nil)() } // want "NewCall takes no arguments"

// Copies of a value type share the state its constructor creates.
type Hooks struct{ data *map[string]int }

func NewHooks() Hooks { return Hooks{data: &map[string]int{}} }

func (h Hooks) Get(key string) int { return (*h.data)[key] }

type Table struct{ rows map[string]int }

func NewTable() Table { return Table{rows: map[string]int{}} }

type Queue struct{ items chan int }

func NewQueue() Queue { return Queue{items: make(chan int)} }

// A pointer-receiver method could let the zero value initialize itself.
type Lazy struct{ rows map[string]int }

func NewLazy() Lazy { return Lazy{rows: map[string]int{}} } // want "NewLazy takes no arguments"

func (l *Lazy) Put(key string) {
	if l.rows == nil {
		l.rows = map[string]int{}
	}
	l.rows[key] = 1
}

// Index's methods write to its map, which the zero value lacks. Only the
// constructor makes one.
type Index struct{ entries map[string]int }

func NewIndex() *Index { return &Index{entries: map[string]int{}} }

func (i *Index) Put(key string) { i.entries[key] = len(i.entries) }

// Journal's zero value already behaves as the constructed one: the package
// treats a nil slice of lines as an empty one wherever it uses it.
type Journal struct {
	lines []string
	other []string
}

func NewJournal() *Journal { return &Journal{lines: make([]string, 0), other: []string{}} }

func (j *Journal) Add(line string) { j.lines = append(j.lines, line) }

func (j *Journal) Use() int {
	for range j.lines {
	}
	copied := make([]string, len(j.lines)+cap(j.other))
	copy(copied, j.lines)
	j.other = append(j.other, j.lines...)
	j.lines = nil
	return len(j.lines[0]) + len(j.other)
}

// Report hands its slice to callers, who can tell nil from empty.
type Report struct{ rows []string }

func NewReport() *Report { return &Report{rows: make([]string, 0)} } // want "NewReport takes no arguments"

func (r *Report) Rows() []string { return r.rows }

// Exposed's slice is exported: importers can tell nil from empty.
type Exposed struct{ Rows []string }

func NewExposed() *Exposed { return &Exposed{Rows: []string{}} } // want "NewExposed takes no arguments"

// Sized's slice is made with a capacity, which the zero value lacks.
type Sized struct{ rows []string }

func NewSized() *Sized { return &Sized{rows: make([]string, 0, 8)} } // want "NewSized takes no arguments"

// Filled's slice is made with a length.
type Filled struct{ rows []string }

func NewFilled() *Filled { return &Filled{rows: make([]string, 1)} } // want "NewFilled takes no arguments"

// Literal's slice has an element.
type Literal struct{ rows []string }

func NewLiteral() *Literal { return &Literal{rows: []string{"x"}} } // want "NewLiteral takes no arguments"

// Copied appends its slice to a new one, which keeps nil a nil.
type Copied struct{ rows []string }

func NewCopied() *Copied { return &Copied{rows: []string{}} } // want "NewCopied takes no arguments"

func (c *Copied) More() []string { return append(c.rows, "x") }

// Moved appends to its slice and stores the result elsewhere.
type Moved struct{ rows, kept []string }

func NewMoved() *Moved { return &Moved{rows: []string{}} } // want "NewMoved takes no arguments"

func (m *Moved) Keep() { m.kept = append(m.rows, "x") }

// Twice assigns two values at once, one of them the append.
type Twice struct{ rows []string }

func NewTwice() *Twice { return &Twice{rows: []string{}} } // want "NewTwice takes no arguments"

func (t *Twice) Add() (n int) {
	t.rows, n = append(t.rows, "x"), 1
	return n
}

// Sliced reslices its slice, which keeps nil a nil.
type Sliced struct{ rows []string }

func NewSliced() *Sliced { return &Sliced{rows: []string{}} } // want "NewSliced takes no arguments"

func (s *Sliced) Reset() { s.rows = s.rows[:0] }

// Converted converts its slice.
type Names []string

type Converted struct{ rows []string }

func NewConverted() *Converted { return &Converted{rows: []string{}} } // want "NewConverted takes no arguments"

func (c *Converted) Names() Names { return Names(c.rows) }

// Appended appends to its slice and stores it in a variable.
type Appended struct{ rows []string }

func NewAppended() *Appended { return &Appended{rows: []string{}} } // want "NewAppended takes no arguments"

func (a *Appended) More() {
	var rows []string
	rows = append(a.rows, "x")
	_ = rows
}

// Serializer holds no state: every value of it is its zero value.
type Serializer struct{}

type Stateless struct {
	serializer Serializer
	none       [0]int
	empties    [2]struct{}
}

func newSerializer() *Serializer { return &Serializer{} }

func NewStateless() Stateless {
	return Stateless{serializer: *newSerializer(), none: [0]int{}, empties: [2]struct{}{}}
}

// Zeroes sets every field to its zero value, by name or by position.
type State int

const State0 State = iota

type Zeroes struct {
	state State
	name  string
	next  *Zeroes
	inner struct{ n int }
	grid  [2]int
}

func NewZeroes() *Zeroes {
	return &Zeroes{State0, "", nil, struct{ n int }{}, [2]int{}}
}

// Inner sets a struct field to a literal that is not zero.
type Inner struct{ inner struct{ n int } }

func NewInner() *Inner { return &Inner{inner: struct{ n int }{n: 1}} } // want "NewInner takes no arguments"

// Grid sets an array field to a literal that is not zero.
type Grid struct{ grid [2]int }

func NewGrid() *Grid { return &Grid{grid: [2]int{1}} } // want "NewGrid takes no arguments"

// Holder points to a new value, which the zero value does not.
type Holder struct{ held *int }

func NewHolder() *Holder { return &Holder{held: new(int)} } // want "NewHolder takes no arguments"

// Chained's array of arrays holds state.
type Chained struct{ grid [1][1]int }

func NewChained() *Chained { return &Chained{grid: [1][1]int{{1}}} } // want "NewChained takes no arguments"

// Ledger has no constructor: its zero value is what callers use.
type Ledger struct{ lines []string }

func (l *Ledger) Add(line string) { l.lines = append(l.lines, line) }

// Dialer calls the function its constructor sets.
type Dialer struct{ dial func() error }

func NewDialer() *Dialer { return &Dialer{dial: func() error { return nil }} }

func (d *Dialer) Dial() error { return d.dial() }

// Waiter waits. The zero value is ready to use.
type Waiter struct{ done chan struct{} }

func NewWaiter() *Waiter { return &Waiter{done: make(chan struct{})} } // want "NewWaiter takes no arguments"

func (w *Waiter) Wait() { <-w.done }

// Client embeds a registry whose zero value is not useful.
type Client struct{ Index }

func NewClient() *Client { return &Client{Index: *NewIndex()} }

// A value type without shared state could have a useful zero value.
type Count struct{ n int }

func NewCount() Count { return Count{n: 1} } // want "NewCount takes no arguments"

func (c Count) Value() int { return c.n }

var shared = []string{}

// Borrowed's slice is a value the package holds elsewhere.
type Borrowed struct{ rows []string }

func NewBorrowed() *Borrowed { return &Borrowed{rows: shared} } // want "NewBorrowed takes no arguments"
