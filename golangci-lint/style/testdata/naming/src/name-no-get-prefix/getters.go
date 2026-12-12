package getters

import (
	"name-no-get-prefix/lib"
	"name-no-get-prefix/mid"
)

type T struct{}

func (T) GetName() string { return "" } // want `name the getter Name, not GetName`

func (T) Get() int { return 0 }

func (T) GetSized(n int) string { return "" }

func (T) GetNothing() {}

func (T) Getaway() int { return 0 }

func GetFree() int { return 0 }

var x = 1

var _ = mid.Hold{}

// The interface is where the name is chosen.
type labeled interface {
	GetTag() string // want `name the getter Tag, not GetTag`
	GetWith(n int) string
	GetNone()
	Getaway() int
	lib.Closer
}

// TagImpl implements the package's own interface.
type TagImpl struct{}

func (TagImpl) GetTag() string             { return "" }
func (TagImpl) GetWith(n int) string       { return "" }
func (TagImpl) GetNone()                   {}
func (TagImpl) Getaway() int               { return 0 }
func (TagImpl) Close()                     {}
func (TagImpl) GetOther() string           { return "" } // want `name the getter Other, not GetOther`
func (Set[E]) GetTag() string              { return "" }
func (Set[E]) GetWith(n int) string        { return "" }
func (Set[E]) GetNone()                    {}
func (Set[E]) Getaway() int                { return 0 }
func (Set[E]) Close()                      {}
func (*PointerLabel) GetLabel() string     { return "" }
func (ValueLabel) GetLabel() string        { return "" }
func (WrongLabel) GetLabel() int           { return 0 } // want `name the getter Label, not GetLabel`
func (HalfSized) GetSize() int             { return 0 } // want `name the getter Size, not GetSize`
func (FullSized) GetSize() int             { return 0 }
func (FullSized) Reset()                   {}
func (Distant) GetDistance() int           { return 0 } // want `name the getter Distance, not GetDistance`
func (Boxed) GetItem() int                 { return 0 }
func (Crated) GetItem() (int, bool)        { return 0, false } // want `name the getter Item, not GetItem`
func (Converter[E]) GetFormat() E          { var e E; return e }
func (Shadowed) GetTaskID() int            { return 0 }
func (Shadowed) GetValue() int             { return 0 }
func (Shadowed) GetPointer() int           { return 0 }
func (*Shadowed) Pointer() int             { return 0 }
func (Shadowed) Value() int                { return 0 }
func (Promoted) GetOwner() string          { return "" }
func (Promoted) GetBaseMethod() string     { return "" }
func (Promoted) GetSibling() string        { return "" } // want `name the getter Sibling, not GetSibling`
func (Base) BaseMethod() string            { return "" }
func (Unrelated) GetAnything() interface{} { return nil } // want `name the getter Anything, not GetAnything`

type (
	Set[E any]       struct{}
	PointerLabel     struct{}
	ValueLabel       struct{}
	WrongLabel       struct{}
	HalfSized        struct{}
	FullSized        struct{}
	Distant          struct{}
	Boxed            struct{}
	Crated           struct{}
	Converter[E any] struct{}
	Unrelated        struct{}
)

// Shadowed already has fields and methods with the suggested names.
type Shadowed struct {
	TaskID int
}

// Base is embedded in Promoted.
type Base struct {
	Owner string
}

// Promoted gets Owner and BaseMethod from Base.
type Promoted struct {
	Base
}

// Box is generic: Boxed implements it, since it has GetItem with the same
// number of parameters and results; Crated's GetItem has two results.
type Box[E any] interface {
	GetItem() E // want `name the getter Item, not GetItem`
}

// both already has the suggested name.
type Formatter[E any] interface {
	GetFormat() E // want `name the getter Format, not GetFormat`
}

type both interface {
	GetID() string
	ID() string
}

// payloadGetter matches the protocol buffer message's getter.
type payloadGetter interface {
	GetPayload() string
}

// countGetter has the name of a protocol buffer getter but not its
// signature.
type countGetter interface {
	GetCount() string // want `name the getter Count, not GetCount`
}

// plainGetter matches a getter of a type that is not a protocol buffer
// message.
type plainGetter interface {
	GetPlain() string // want `name the getter Plain, not GetPlain`
}

func use(v interface {
	GetAge() int // want `name the getter Age, not GetAge`
}) {
	func() {
		type local interface {
			GetLocal() int // want `name the getter Local, not GetLocal`
		}
	}()
}

var (
	_ labeled   = TagImpl{}
	_ labeled   = Set[int]{}
	_ lib.Named = &PointerLabel{}
	_ lib.Named = ValueLabel{}
	_ lib.Sized = FullSized{}
	_ both
	_ payloadGetter = &lib.Msg{}
	_ countGetter
	_ plainGetter = lib.Plain{}
	_ Box[int]
	_ lib.NamedAlias
	_ = lib.Version
)
