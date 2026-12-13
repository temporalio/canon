package semantics

type Mixed struct{} // want `methods of Mixed mix value and pointer receivers; pick one semantics`

func (Mixed) A() {}

func (*Mixed) B() {}

type Ptr struct{}

func (*Ptr) A() {}

func NewPtr() Ptr { return Ptr{} } // want `NewPtr returns Ptr by value, but Ptr has only pointer receivers; return a pointer`

func GoodPtr() *Ptr { return &Ptr{} }

type Val struct{}

func (Val) A() {}

func NewVal() *Val { return &Val{} } // want `NewVal returns \*Val, but Val has only value receivers; return the value`

func GoodVal() Val { return Val{} }

type Gen[T any] struct{} // want `methods of Gen mix value and pointer receivers; pick one semantics`

func (g *Gen[T]) A() {}

func (g Gen[T]) B() {}

type Pair[K, V any] struct{}

func (p *Pair[K, V]) A() {}

type NoMethods struct{}

func Plain() (int, []string, NoMethods) { return 0, nil, NoMethods{} }

func NoResult() {}

// UUID uses value semantics; Scan and UnmarshalJSON decode into it.
type UUID []byte

func (u UUID) String() string { return string(u) }

func (u *UUID) Scan(src any) error { return nil }

func (u *UUID) UnmarshalJSON(data []byte) error { return nil }

func NewUUID() UUID { return nil }

// Attributes decodes only.
type Attributes map[string]any

func (a *Attributes) Scan(src any) error { return nil }

func NewAttributes() Attributes { return nil }

// Scanner's Scan is not decoding: it does not return only an error.
type Scanner struct{} // want `methods of Scanner mix value and pointer receivers; pick one semantics`

func (s Scanner) Text() string { return "" }

func (s *Scanner) Scan() bool { return false }

// Parser's Parse is not one of the decoding methods.
type Parser struct{} // want `methods of Parser mix value and pointer receivers; pick one semantics`

func (p Parser) Name() string { return "" }

func (p *Parser) Parse(data []byte) error { return nil }

// Counter's Scan returns more than an error.
type Counter int // want `methods of Counter mix value and pointer receivers; pick one semantics`

func (c Counter) Value() int { return int(c) }

func (c *Counter) Scan(src any) (int, error) { return 0, nil }

// Valued's Scan has a value receiver like its other methods.
type Valued struct{}

func (v Valued) Scan(src any) error { return nil }

func (v Valued) Name() string { return "" }

func NewValued() *Valued { return nil } // want `NewValued returns \*Valued, but Valued has only value receivers; return the value`

// Wrong's Scan returns a non-error type.
type Wrong struct{} // want `methods of Wrong mix value and pointer receivers; pick one semantics`

func (w Wrong) Name() string { return "" }

func (w *Wrong) Scan(src any) string { return "" }
