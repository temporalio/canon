// Package coreapiwire measures, encodes and decodes messages: the
// parameters and results doing so are at the wire format.
package coreapiwire

import (
	"google.golang.org/protobuf/proto"

	v1 "project/api/wire/v1"
)

// IsEmpty measures the message it takes.
func IsEmpty(p *v1.Link) bool { return proto.Size(p) == 0 }

// Total measures each element of the slice it takes.
func Total(links []*v1.Link) int {
	n := 0
	for _, l := range links {
		n += l.Size()
	}
	return n
}

// Sum measures through a function of the package.
func Sum(links []*v1.Link) int { return total(links) }

func total(links []*v1.Link) int {
	all := links
	for i := range all {
		_ = i
	}
	first, rest := all[0], all[1:]
	_ = rest
	return first.Size() + Total(all)
}

// Mixed measures one message and only reads the other.
func Mixed(p *v1.Link, other *v1.Link) int { return p.Size() + len(other.URL) } // want "Mixed exposes a proto type"

// Field measures a message read from a field, not the holder.
func Field(h *v1.Holder) int { return h.Link.Size() + h.GetLink().Size() } // want "Field exposes a proto type"

// Encode encodes the message it takes into the blob it returns.
func Encode(p *v1.Link) (*v1.Blob, error) {
	data, err := proto.Marshal(p)
	return &v1.Blob{Data: data}, err
}

// EncodeVia returns what an encoding function of the package returns.
func EncodeVia(p *v1.Link) (*v1.Blob, error) { return Encode(p) }

// Decode decodes the blob it takes into the message it returns.
func Decode(b *v1.Blob) (*v1.Link, error) {
	l := &v1.Link{}
	return l, decodeInto(b, l)
}

func decodeInto(b *v1.Blob, m proto.Message) error { return proto.Unmarshal(b.GetData(), m) }

// Load decodes with the message's own method.
func Load(b []byte) *v1.Link {
	l := &v1.Link{}
	_ = l.Unmarshal(b)
	return l
}

// Named fills its named result and returns it bare.
func Named(b *v1.Blob) (l *v1.Link, err error) {
	l = &v1.Link{}
	err = proto.Unmarshal(b.Data, l)
	return
}

func sizes(prefix string, links ...*v1.Link) int {
	n := len(prefix)
	for _, l := range links {
		n += proto.Size(l)
	}
	return n
}

// Many passes its messages to a variadic parameter that is measured.
func Many(a, b *v1.Link) int { return sizes("links", a, b) }

func measure[T proto.Message](m T) int { return proto.Size(m) }

// Generic measures through a generic function.
func Generic(l *v1.Link) int { return measure(l) }

// Indirect measures its parameter but returns a message from a function
// value, which is not in wire form.
func Indirect(p *v1.Link, f func() *v1.Link) *v1.Link { // want "Indirect exposes a proto type"
	_ = p.Size()
	return f()
}

// Copied returns a message holding no encoding.
func Copied(p *v1.Link) *v1.Holder { // want "Copied exposes a proto type"
	_ = p.Size()
	return &v1.Holder{Link: nil}
}

// Compared passes messages to a protobuf function that is no wire
// operation.
func Compared(a, b *v1.Link) bool { return proto.Equal(a, b) } // want "Compared exposes a proto type"

// Bag has a Size method of its own: it is no message.
type Bag struct{ items []string }

func (b Bag) Size() int { return len(b.items) }

// Counted calls a Size method that is no wire operation.
func Counted(p *v1.Link, b Bag) int { return b.Size() + len(p.URL) } // want "Counted exposes a proto type"

// Odd exercises expressions that name no variable.
func Odd(p *v1.Link, f func() []byte) (*v1.Link, error) { // want "Odd exposes a proto type"
	var holder v1.Holder
	holder.Encoded = &v1.Blob{}
	holder.Encoded.Data, _ = proto.Marshal(&v1.Link{})
	data := f()
	_ = proto.Unmarshal(v1.Bytes, p)
	_ = proto.Unmarshal(f(), p)
	_ = proto.Size(holder.GetLink())
	_ = data
	_ = p
	holder.Link = p
	pointer := &p
	_ = proto.Size(*pointer)
	return &v1.Link{URL: string(data)}, nil
}

// Validator validates links.
type Validator interface {
	Add(links []*v1.Link) error
	Check(h *v1.Holder) error // want "Validator.Check exposes a proto type"
}

type validator struct{}

func (v *validator) Add(links []*v1.Link) error {
	_ = Total(links)
	return nil
}

func (v *validator) Check(h *v1.Holder) error { return nil }

// other has methods of the same names without implementing Validator.
type other struct{}

func (other) Add(links []*v1.Link) {}

// Add is a function named like the method.
func Add(links []*v1.Link) int { return Total(links) }
