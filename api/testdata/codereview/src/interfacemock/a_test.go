package interfacemock

type fakeStore struct{}

func (fakeStore) Get() int { return 1 }

type fakeTwo struct{}

func (fakeTwo) Put() {}

type fakeComponent struct{}

func (fakeComponent) State() int   { return 1 }
func (fakeComponent) Name() string { return "" }

type fakeBase struct{}

func (fakeBase) ID() int { return 1 }

type fakeConcrete struct{}

func (fakeConcrete) Do() {}

func useInTest(c Concrete) { c.Do() }

type fakeBalancer struct{}

func (fakeBalancer) Pick() int { return 1 }
