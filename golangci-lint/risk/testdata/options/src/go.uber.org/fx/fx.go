package fx

import "go.uber.org/dig"

// In marks a parameter object the injector fills. As in fx itself, it is an
// alias of dig.In.
type In = dig.In

// Out marks a result object.
type Out struct{}
