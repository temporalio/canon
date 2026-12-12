package pb

type reflection struct{}

type Message struct {
	Name  string
	Count int32
	Plain int
}

func (m *Message) ProtoReflect() reflection { return reflection{} }

func (m *Message) GetName() string {
	if m == nil {
		return ""
	}
	return m.Name
}

func (m *Message) GetCount() int32 {
	if m == nil {
		return 0
	}
	return m.Count
}

type Other struct {
	Name string
}

func (o Other) GetName() string { return o.Name }

type Interface interface {
	ProtoReflect() reflection
}
