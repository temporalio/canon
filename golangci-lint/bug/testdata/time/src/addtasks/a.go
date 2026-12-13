package addtasks

type Category struct{ id int }

var (
	CategoryTransfer    = Category{1}
	CategoryTimer       = Category{2}
	CategoryReplication = Category{3}
)

type Task int

type Request struct {
	ShardID int
	Tasks   map[Category][]Task
}

type ShardContext struct{}

func (ShardContext) AddTasks(int)                    {}
func (ShardContext) AccumulatedSkippedDuration() int { return 0 }
func (ShardContext) Other()                          {}

type MutableState struct{ Now int }

func (*MutableState) AddTasks(int)                       {}
func (*MutableState) PopTasks() map[Category][]Task      { return nil }
func (*MutableState) GenerateTasks() map[Category][]Task { return nil }

var value = 1

func bad(s ShardContext, m *MutableState) {
	s.AddTasks(m.Now) // want `AddTasks on ShardContext needs its task times converted from logical to physical time`
}

func good(s ShardContext, m *MutableState) {
	s.AddTasks(m.Now - s.AccumulatedSkippedDuration())
}

func pointer(s *ShardContext, m *MutableState) {
	s.AddTasks(value + m.Now) // want `AddTasks on ShardContext needs`
}

func mutable(m *MutableState) {
	m.AddTasks(value)
}

func others(s ShardContext, m *MutableState) {
	s.Other()
	println(value, m.Now)
}

// noLogicalTime adds tasks it did not get from a logical clock, such as
// tasks deserialized from persistence.
func noLogicalTime(s ShardContext) {
	s.AddTasks(value)
}

func external()
