package app

import (
	"fmt"

	"example.com/app/inner" // want `root domain package imports example.com/app/inner; it may import only the standard library`
	"example.com/dep"       // want `root domain package imports example.com/dep; it may import only the standard library`
)

var (
	_ = fmt.Sprint
	_ = dep.Thing{}
	_ = inner.X
)
