package addtasks

type TemporalState struct{ Now int }

func (*TemporalState) accumulatedSkippedDuration() int                     { return 0 }
func (*TemporalState) ToPhysicalTimeWithCurrentTimeSkippingOffset(int) int { return 0 }

// helper converts with Temporal's lowercase helper.
func helper(s ShardContext, m *MutableState, t *TemporalState) {
	s.AddTasks(m.Now - t.accumulatedSkippedDuration())
}

// conversion converts with Temporal's conversion method.
func conversion(s ShardContext, m *MutableState, t *TemporalState) {
	physical := t.ToPhysicalTimeWithCurrentTimeSkippingOffset(m.Now)
	s.AddTasks(physical)
}

// inClosure adds the tasks in a function literal.
func inClosure(s ShardContext, m *MutableState) func() {
	_ = m.Now
	return func() { s.AddTasks(value) } // want `AddTasks on ShardContext needs`
}

// packageLevel is a function literal outside any function declaration.
var packageLevel = func(s ShardContext, m *MutableState) {
	s.AddTasks(m.Now) // want `AddTasks on ShardContext needs`
}

// packageLevelConverted converts in a function literal outside any
// function declaration.
var packageLevelConverted = func(s ShardContext, m *MutableState, t *TemporalState) {
	s.AddTasks(t.ToPhysicalTimeWithCurrentTimeSkippingOffset(m.Now))
}
