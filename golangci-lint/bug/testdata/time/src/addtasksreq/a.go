package addtasksreq

import "context"

type Category struct{ id int }

var (
	CategoryTransfer    = Category{1}
	CategoryTimer       = Category{2}
	CategoryReplication = Category{3}
)

// tasks stands in for an imported package of categories.
var kinds = struct{ CategoryTransfer, CategoryTimer Category }{}

type Task int

type Request struct {
	ShardID int
	Tasks   map[Category][]Task
}

type ShardContext struct{}

func (ShardContext) AddTasks(*Request, ...any) {}

type MutableState struct{}

func (*MutableState) PopTasks() map[Category][]Task      { return nil }
func (*MutableState) GenerateTasks() map[Category][]Task { return nil }

type Other struct{}

func (Other) PopTasks() map[Category][]Task { return nil }

func popped(s ShardContext, m *MutableState) {
	s.AddTasks(&Request{ShardID: 1, Tasks: m.PopTasks()})
}

func immediate(s ShardContext, m *MutableState, tasks []Task) {
	s.AddTasks(&Request{Tasks: map[Category][]Task{CategoryTransfer: m.GenerateTasks()[CategoryTransfer]}})
	s.AddTasks(&Request{Tasks: map[Category][]Task{CategoryReplication: tasks, CategoryTransfer: tasks}})
	s.AddTasks(&Request{}, map[Category][]Task{CategoryTransfer: tasks})
	s.AddTasks(&Request{Tasks: map[Category][]Task{}})
	s.AddTasks(&Request{Tasks: map[Category][]Task{kinds.CategoryTransfer: nil}})
	s.AddTasks(&Request{Tasks: map[Category][]Task{CategoryReplication: tasks}}, context.Background())
}

func contextOnly(ctx context.Context, s ShardContext, m *MutableState, generated map[Category][]Task) {
	s.AddTasks(&Request{Tasks: generated}, ctx)                // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: m.PopTasks()}, error(nil), ctx) // want `AddTasks on ShardContext needs`
	_ = m.PopTasks()
}

func scheduled(s ShardContext, m *MutableState, tasks []Task, other Other, generated map[Category][]Task) {
	s.AddTasks(&Request{Tasks: map[Category][]Task{CategoryTimer: m.GenerateTasks()[CategoryTimer]}}) // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: map[Category][]Task{CategoryTransfer: tasks, CategoryTimer: tasks}})   // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: m.GenerateTasks()})                                                    // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: other.PopTasks()})                                                     // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: generated})                                                            // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{ShardID: 1})                                                                  // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: m.PopTasks()}, generated)                                              // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: m.PopTasks()}, []map[Category][]Task{generated}[0])                    // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: map[Category][]Task{tasksKey(): tasks}})                               // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: map[Category][]Task{kinds.CategoryTimer: nil}})                        // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: popper()()})                                                           // want `AddTasks on ShardContext needs`
	s.AddTasks(&Request{Tasks: m.PopTasks()}, []Task{1})                                              // want `AddTasks on ShardContext needs`
}

func tasksKey() Category { return CategoryTransfer }

func popper() func() map[Category][]Task { return nil }
