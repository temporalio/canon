package proto

// Message is a protobuf message.
type Message interface{ ProtoReflect() any }

func Size(m Message) int { return 0 }

func Marshal(m Message) ([]byte, error) { return nil, nil }

func Unmarshal(b []byte, m Message) error { return nil }

func Equal(a, b Message) bool { return false }
