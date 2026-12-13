// Package lib declares interfaces and a protocol buffer message for the
// getter-get-prefix tests to implement and match.
package lib

// Named is implemented by getters in package getters.
type Named interface {
	GetLabel() string // want `name the getter Label, not GetLabel`
}

// NamedAlias is an alias, not a declaration of its own.
type NamedAlias = Named

// Sized needs both methods.
type Sized interface {
	GetSize() int // want `name the getter Size, not GetSize`
	Reset()
}

// Closer has no getter.
type Closer interface {
	Close()
}

// Msg stands in for a generated protocol buffer message.
type Msg struct{}

func (*Msg) ProtoReflect() any { return nil }

func (*Msg) GetPayload() string { return "" } // want `name the getter Payload, not GetPayload`

func (*Msg) GetCount() int { return 0 } // want `name the getter Count, not GetCount`

func (*Msg) Reset() {}

// Plain is not a protocol buffer message.
type Plain struct{}

func (Plain) GetPlain() string { return "" } // want `name the getter Plain, not GetPlain`

// Version is not a type.
const Version = 1
