package protogetter

import "example.com/pb"

type box struct {
	M *pb.Message
}

func kept(b box) string {
	m := b.M
	return m.Name // want "read Name through GetName"
}

func suppressed(b box) string {
	m := b.M
	return m.Name //nolint:protogetter // b.M is set by the constructor
}
