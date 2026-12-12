package interfacemock

type Store interface{ Get() int } // want "interface Store has one real implementation, realStore, plus test doubles"

type realStore struct{}

func (realStore) Get() int { return 0 }

type Two interface{ Put() }

type first struct{}

func (first) Put() {}

type second struct{}

func (second) Put() {}

type NoDouble interface{ X() }

type only struct{}

func (only) X() {}

// Component is consumed here: the package calls its methods through
// interface values. Implementations elsewhere are invisible to the analyzer.
type Component interface {
	State() int
	Name() string
}

type core struct{}

func (core) State() int   { return 0 }
func (core) Name() string { return "" }

// Run consumes Component.
func Run(c Component) int { return c.State() }

// Embedding consumes Base through an embedding interface.
type Base interface{ ID() int }

type Outer interface {
	Base
	More()
}

type baseImpl struct{}

func (baseImpl) ID() int { return 0 }

func useOuter(o Outer) int { return o.ID() }

// Concrete is only called on its concrete implementation.
type Concrete interface{ Do() } // want "interface Concrete has one real implementation, concreteImpl, plus test doubles"

type concreteImpl struct{ field int }

func (concreteImpl) Do() {}

func useConcrete(c concreteImpl) int {
	c.Do()
	return c.field
}

// Balancer is consumed by generated code only, as a generated RPC client
// consumes the load balancer it routes with.
type Balancer interface{ Pick() int }

type defaultBalancer struct{}

func (defaultBalancer) Pick() int { return 0 }

type client struct{ balancer Balancer }
