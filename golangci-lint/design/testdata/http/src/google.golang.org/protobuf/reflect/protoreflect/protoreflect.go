// Package protoreflect stands in for the protocol buffer reflection API.
package protoreflect

// Message is a reflective view of a message.
type Message interface {
	Descriptor() string
}
