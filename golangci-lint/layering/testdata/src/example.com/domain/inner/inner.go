package inner

import "example.com/dep"

type X struct{}

func Exposed() dep.Thing { return dep.Thing{} }
