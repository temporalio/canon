// Package coreapiconvert converts between messages and Go types: a
// conversion must name the message it converts.
package coreapiconvert

import (
	"errors"

	v1 "project/api/types/v1"
)

// Partition is what a task queue message parses into.
type Partition interface{ Name() string }

type partition struct{ name string }

func (p partition) Name() string { return p.name }

// PartitionFromProto parses a message into an interface of this package.
func PartitionFromProto(p *v1.Status) (Partition, error) {
	if p.Name == "" {
		return nil, errors.New("no name")
	}
	return partition{name: p.Name}, nil
}

// Key is a Go type.
type Key struct{ Name string }

// KeyFromProto converts a message into a struct.
func KeyFromProto(p *v1.Status) Key { return Key{Name: p.GetName()} }

// KeyToProto converts a struct into a message.
func KeyToProto(k Key) *v1.Status { return &v1.Status{Name: k.Name} }

// Count computes a number from a message: a number is no representation of
// it.
func Count(p *v1.Status) int64 { return p.Count } // want "Count exposes a proto type"

// Check validates a message.
func Check(p *v1.Status) error { return check(p.Name) } // want "Check exposes a proto type"

func check(name string) error { return nil }

// Mock returns what a function field returns.
type Mock struct{ Handle func() *v1.Status }

func (m *Mock) Get() *v1.Status { // want "Get exposes a proto type"
	if m.Handle != nil {
		return m.Handle()
	}
	return &v1.Status{}
}

// Convert converts one message and takes another.
func Convert(p *v1.Status, extra *v1.Pair) Key { return Key{Name: p.Name} } // want "Convert exposes a proto type"

// Holder wraps a message.
type Holder struct{ S *v1.Status }

// Wrap keeps the message rather than converting it.
func Wrap(p *v1.Status) Holder { // want "Wrap exposes a proto type"
	_ = p.Name
	return Holder{S: p}
}

// Restructure builds one message from another.
func Restructure(p *v1.Status) *v1.Pair { return &v1.Pair{A: p.Count} } // want "Restructure exposes a proto type"

// Make builds a message from nothing.
func Make() *v1.Status { return &v1.Status{} } // want "Make exposes a proto type"

// FromName builds a message from a string.
func FromName(name string) *v1.Status { return &v1.Status{Name: name} } // want "FromName exposes a proto type"

// ID is a named string.
type ID string

// FromID builds a message from a named string.
func FromID(id ID) *v1.Status { return &v1.Status{Name: string(id)} } // want "FromID exposes a proto type"

// Converter converts messages.
type Converter interface {
	FromProto(p *v1.Status) Key
	Raw(p *v1.Status) int64 // want "Converter.Raw exposes a proto type"
}

type converter struct{}

func (converter) FromProto(p *v1.Status) Key { return Key{Name: p.Name} }

func (converter) Raw(p *v1.Status) int64 { return p.Count }
