package unrooted

import "example.com/dep"

type Service interface{ Do(dep.Thing) }

// MockService is a test double, but without a root domain package the module
// does not use the layout, so it has no shared mock package to belong in.
type MockService struct{}
