package historical

// Proto is a generated protocol buffer message holding the offset.
type Proto struct{ AccumulatedSkippedDuration int }

// GetAccumulatedSkippedDuration is its generated getter.
func (p *Proto) GetAccumulatedSkippedDuration() int { return p.AccumulatedSkippedDuration }

func getter(i Info, p *Proto) int {
	return i.GetStartTime() - p.GetAccumulatedSkippedDuration() // want `GetStartTime is historical`
}
