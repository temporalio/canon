package protocopy

import "example.com/pb"

func a(m pb.Message) {} // want "pb.Message is a message copied by value"

func b(m *pb.Message, other pb.Message) *pb.Message { // want "pb.Message is a message copied by value"
	c := *m // want "pb.Message is a message copied by value"
	_ = c
	var d pb.Message
	_ = d
	e := pb.Message{}
	_ = e
	var f, g = 1, &pb.Message{}
	_, _ = f, g
	var h = pb.Message{Name: "x"}
	_ = h
	var i = other // want "pb.Message is a message copied by value"
	_ = i
	var j, k = pb.Message{}, other // want "pb.Message is a message copied by value"
	_, _ = j, k
	e = pb.Message{}
	l, n := pb.Message{}, 1
	_, _ = l, n
	o, p := other, pb.Message{}
	_, _ = o, p
	var q, r pb.Message = pb.Message{}, pb.Message{}
	_, _ = q, r
	var s, t = two() // want "pb.Message is a message copied by value"
	_, _ = s, t
	use(pb.Message{}) // want "pb.Message is a message copied by value"
	return &pb.Message{Name: "x"}
}

func use(any) {}

func two() (pb.Message, int) { // want "pb.Message is a message copied by value"
	return pb.Message{}, 0 // want "pb.Message is a message copied by value"
}

type holder struct {
	m pb.Message // want "pb.Message is a message copied by value"
	p *pb.Message
	o pb.Other
	i pb.Interface
}

func c() (pb.Message, error) { // want "pb.Message is a message copied by value"
	return pb.Message{}, nil // want "pb.Message is a message copied by value"
}

var _ *pb.Message

// A wrapper that embeds a pointer to a message shares the message when copied.
type wrapper struct {
	*pb.Message
}

type embedded struct {
	pb.Message // want "pb.Message is a message copied by value"
}

func wrappers(w wrapper, e embedded) {} // want "embedded is a message copied by value"
