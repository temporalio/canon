package constructorrequired

import "testing"

type Service struct{ store Getter } // want "Service has behavior and private state; give it a NewService constructor"

func (s *Service) Run() { s.store.Get() }

type Data struct{ Name string }

func (d Data) String() string { return d.Name }

type Plain struct{ name string }

type unexported struct{ n int }

func (u *unexported) m() {}

type Good struct{ name string }

func (g *Good) Run() {}

func NewGood() *Good { return nil }

type Prefixed struct{ n int }

func (p *Prefixed) Run() {}

func NewBufferedPrefixed() (*Prefixed, error) { return nil, nil }

type Wrong struct{ n map[string]int } // want "Wrong has behavior and private state"

func (w *Wrong) Run() { w.n["run"]++ }

func NewWrong() int { return 0 }

func (w *Wrong) NewWrong() *Wrong { return nil }

func MakeOtherWrong() Good { return Good{} }

// Impl's constructor is named after the interface it implements.
type Impl struct{ n int }

func (i *Impl) Run() {}

func NewLimiter() *Impl { return nil }

// Controller's constructor is an fx provider.
type Controller struct{ n int }

func (c *Controller) Run() {}

func ControllerProvider() (*Controller, error) { return nil, nil }

type ValueBuilt struct{ n int }

func (v ValueBuilt) Run() {}

func Build() ValueBuilt { return ValueBuilt{} }

func NewOtherWrong() *Good { return nil }

func NewNothingWrong() {}

type Iface interface{ M() }

var x = 1

const y = 2

// Store's constructor returns the interface it implements.
type Store struct{ session int }

func (s *Store) Get() int { return s.session }

type Getter interface{ Get() int }

func NewStore(session int) (Getter, error) { return &Store{session: session}, nil }

// ObsoleteTask's constructor returns error, the idiom for error types.
type ObsoleteTask struct {
	Message string
	st      int
}

func (e *ObsoleteTask) Error() string { return e.Message }

func NewObsoleteTask(msg string) error { return &ObsoleteTask{Message: msg} }

// Unbuilt's interface-returning function builds something else.
type Unbuilt struct{ n *int } // want "Unbuilt has behavior and private state"

func (u *Unbuilt) Get() int { return *u.n }

func NewUnbuilt() Getter { return &Store{} }

func NewUnbuiltPair() (Getter, error) { return nil, nil }

func newBare() (g Getter) { return }

// Baseline is made by a checker's method, a factory.
type Baseline struct{ objects []int }

func (b Baseline) contains(n int) bool { return len(b.objects) > n }

type Checker struct{ n int }

func (c *Checker) Run() {}

func NewChecker() *Checker { return nil }

func (c *Checker) IgnoreCurrent() Baseline { return Baseline{} }

// PersistenceSuite is a test suite: its runner builds and sets it up.
type PersistenceSuite struct {
	t      *testing.T
	cancel func()
}

func (s *PersistenceSuite) T() *testing.T { return s.t }

func (s *PersistenceSuite) SetupTest() { s.cancel = func() {} }

// Config is decoded from YAML: its users set its exported fields.
type Config struct {
	URL      string `yaml:"url"`
	Username string `yaml:"username"`
	client   *int
}

func (c *Config) SetClient(client *int) { c.client = client }

// Mock is configured through its handler fields.
type Mock struct {
	HandleNow  func() int
	HandleName func() string
	values     map[string]string
}

func (m *Mock) Now() int { return m.HandleNow() }

// Even has as many exported fields as unexported ones: not primarily data.
type Even struct { // want "Even has behavior and private state"
	Name string
	n    chan int
}

func (e *Even) Run() { e.n <- 1 }

// Group manages goroutines. The zero value of this type is valid.
type Group struct{ n int }

func (g *Group) Go() {}

type (
	// Counter counts. The zero-value is ready to use.
	Counter struct{ n int }
)

func (c *Counter) Add() {}

// Pool pools. Its zero value is not something callers construct.
type Pool struct{ n func() } // want "Pool has behavior and private state"

func (p *Pool) Get() { p.n() }

// Ready is ready. Its zero value matters. It is
// valid only after Init.
type Ready struct{ n *Store } // want "Ready has behavior and private state"

func (r *Ready) Get() { r.n.Get() }

// Journal's zero value is useful: appending to a nil slice works, so it
// needs no constructor, and Cheney would object to a NewJournal().
type Journal struct{ lines []string }

func (j *Journal) Add(line string) { j.lines = append(j.lines, line) }

// Index's methods write to its map, which the zero value lacks: NewIndex()
// legitimately makes it.
type Index struct{ entries map[string]int }

func (i *Index) Put(key string) { i.entries[key] = len(i.entries) }

func NewIndex() *Index { return &Index{entries: map[string]int{}} }

// Tally makes its map when it first needs it.
type Tally struct{ counts map[string]int }

func (t *Tally) Add(key string) {
	if t.counts == nil {
		t.counts = map[string]int{}
	}
	t.counts[key]++
}

// Guarded reaches through its embedded pointer to call lock.
type Guarded struct { // want "Guarded has behavior and private state"
	*guard
	n int
}

func (g *Guarded) Run() { g.lock() }

type guard struct{}

func (*guard) lock() {}

// Outer holds by value a registry whose zero value is not useful.
type Outer struct{ reg registry } // want "Outer has behavior and private state"

func (o *Outer) Run() { o.reg.put(1) }

type registry struct{ m map[int]int }

func (r *registry) put(n int) { r.m[n] = n }

// Sharded holds such registries in an array.
type Sharded struct{ shards [2]registry } // want "Sharded has behavior and private state"

func (s *Sharded) Run() { s.shards[0].put(1) }

// Box holds a value of its type parameter: the zero value of an int is useful.
type Box[T Getter] struct{ v T }

func (b *Box[T]) Get() int { return b.v.Get() }

// Cache is generic and writes to its map.
type Cache[K comparable] struct{ m map[K]int } // want "Cache has behavior and private state"

func (c *Cache[K]) Put(key K) { c.m[key] = 1 }
