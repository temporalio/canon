package v1

type Status struct {
	Name           string
	SavedTime      int64
	JobStarted int64
	UpdatedAt      int32
	Count          int64
}

func (*Status) ProtoReflect() any { return nil }

func (s *Status) GetSavedTime() int64 { return s.SavedTime }

func (s *Status) GetName() string { return s.Name }

func (s *Status) Other() int64 { return 0 }

type Pair struct {
	A int64
	B int64
}

func (*Pair) ProtoReflect() any { return nil }

func Helper() {}

// Rules is a message holding other messages.
type Rules struct {
	Token      string
	Assignment []*Pair
	Redirect   []*Pair
}

func (*Rules) ProtoReflect() any { return nil }

func (r *Rules) GetAssignment() []*Pair { return r.Assignment }
