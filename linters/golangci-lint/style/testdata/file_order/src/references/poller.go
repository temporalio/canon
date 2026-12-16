package references

type Poller struct{}

func (Poller) Poll() int { return interval() }

func Exported() {}

func interval() int { return 1 }
