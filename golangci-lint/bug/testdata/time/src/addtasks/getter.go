package addtasks

// Info is a generated protocol buffer message holding the offset.
type Info struct{ AccumulatedSkippedDuration int }

// GetAccumulatedSkippedDuration is its generated getter.
func (i *Info) GetAccumulatedSkippedDuration() int { return i.AccumulatedSkippedDuration }

// convertedByGetter converts the task times with the offset read through
// the getter.
func convertedByGetter(s ShardContext, m *MutableState, i *Info) {
	s.AddTasks(m.Now - i.GetAccumulatedSkippedDuration())
}

func unconvertedBesideGetter(s ShardContext, m *MutableState, i *Info) {
	_ = i
	s.AddTasks(m.Now) // want `AddTasks on ShardContext needs`
}
