package smallinterfaces

type TestOnly interface{ Get() int }

type fakeContract struct{}

func (fakeContract) Run() {}
