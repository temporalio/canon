package smallinterfaces

type Big interface { // want "interface Big has 6 members"
	A()
	B()
	C()
	D()
	E()
	F()
}

type Five interface {
	A()
	B()
	C()
	D()
	E()
}

type Store interface { // want "interface Store is declared next to its implementation; define it where it is used"
	Get() int
}

type memStore struct{}

func (memStore) Get() int { return 0 }

func (memStore) Put(int) {}

type Used interface{ Put(int) }

func Save(u Used) {}

type ptrStore struct{}

func (*ptrStore) Load() {}

type Loader interface{ Load() } // want "interface Loader is declared next to its implementation"

type Empty interface{}

type unexported interface{ Get() int }

type Field interface{ Field() }

type holder struct{ f Field }

func (holder) Field() {}

type NotImplemented interface{ Zap() }

type Number int

// Contract is implemented here only by a generated mock and a test fake.
type Contract interface{ Run() }

const limit = 1

// Batch composes Used with one more method: it has two members.
type Batch interface {
	Used
	Close() error
}

type (
	w1 interface{ W1() }
	w2 interface{ W2() }
	w3 interface{ W3() }
	w4 interface{ W4() }
	w5 interface{ W5() }
	w6 interface{ W6() }
)

// Wide embeds six interfaces.
type Wide interface { // want "interface Wide has 6 members"
	w1
	w2
	w3
	w4
	w5
	w6
}

// Producer is consumed, and Batch, which its method returns, is part of
// its contract.
type Producer interface {
	Start(string) Batch
	Stop()
}

func Run(p Producer) {}

type batch struct{}

func (batch) Put(int)      {}
func (batch) Close() error { return nil }

// Result is returned by a function, which does not make it the consumer's.
type Result interface{ Close() error } // want "interface Result is declared next to its implementation"

func Make() Result { return batch{} }

// Option is a functional option, consumed through a variadic parameter.
type Option interface{ Apply(*Server) }

type Server struct{}

type optionFunc func(*Server)

func (f optionFunc) Apply(s *Server) { f(s) }
func (f optionFunc) seal()           {}

func NewServer(opts ...Option) *Server { return &Server{} }

// Sealed is implemented only in this package: no consumer could own it.
type Sealed interface {
	Apply(*Server)
	seal()
}

// Returned is exported, implemented here and returned, never consumed.
type Returned interface { // want "interface Returned is declared next to its implementation"
	Apply(*Server)
	Seal()
}

func (f optionFunc) Seal() {}
