package v1

// Link is a message with its own wire operations, as Temporal's generated
// helpers declare.
type Link struct{ URL string }

func (*Link) ProtoReflect() any { return nil }

func (l *Link) Size() int { return len(l.URL) }

func (l *Link) Marshal() ([]byte, error) { return []byte(l.URL), nil }

func (l *Link) Unmarshal(b []byte) error { l.URL = string(b); return nil }

// Blob carries an encoded message.
type Blob struct{ Data []byte }

func (*Blob) ProtoReflect() any { return nil }

func (b *Blob) GetData() []byte { return b.Data }

// Holder holds a link and its encoding.
type Holder struct {
	Link    *Link
	Encoded *Blob
}

func (*Holder) ProtoReflect() any { return nil }

func (h *Holder) GetLink() *Link { return h.Link }

// Bytes is a package-level encoding.
var Bytes []byte
