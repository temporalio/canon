package v1

type Status struct {
	Name  string
	Count int64
}

func (*Status) ProtoReflect() any { return nil }

func (s *Status) GetName() string { return s.Name }

type Pair struct {
	A int64
	B int64
}

func (*Pair) ProtoReflect() any { return nil }
