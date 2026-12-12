package protomsg

type Message struct{ Name string }

func (*Message) ProtoReflect() any { return nil }
