// Package pb stands in for generated protocol buffer code.
package pb

import "google.golang.org/protobuf/reflect/protoreflect"

// Payloads is a generated message.
type Payloads struct {
	Data []byte
}

// ProtoReflect returns the message's reflective view.
func (*Payloads) ProtoReflect() protoreflect.Message { return nil }

// Message is the interface every generated message implements.
type Message interface {
	ProtoReflect() protoreflect.Message
}

// Encode builds a message.
func Encode(s string) *Payloads { return &Payloads{Data: []byte(s)} }

// Reflector has a ProtoReflect method with a different result: it is not a message.
type Reflector struct{ name string }

// ProtoReflect returns something other than a protoreflect.Message.
func (*Reflector) ProtoReflect() string { return "" }

// Taker has a ProtoReflect method that takes an argument.
type Taker struct{ name string }

// ProtoReflect takes an argument.
func (*Taker) ProtoReflect(int) protoreflect.Message { return nil }
