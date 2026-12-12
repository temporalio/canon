package protogetter

import "example.com/pb"

type box struct {
	M *pb.Message
}

func a(b box, v pb.Message, o pb.Other) string {
	m := b.M
	_ = &m
	m.Name = "x"
	m.Count++
	p := &m.Count
	_ = p
	_ = m.Plain
	_ = v.Count // a message value cannot be nil
	_ = o.Name
	n := m.GetName()
	return m.Name + n // want "read Name through GetName"
}
