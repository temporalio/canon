package b

import (
	"strings"

	"example.com/modnames"
	"example.com/modnames/a"
)

func one(thing *a.Thing) {}

func two(other *a.Thing) {} // want "parameter of type example.com/modnames/a.Thing is named other here but thing in one"

func three(root modnames.Root) {}

func four(base modnames.Root) {} // want "parameter of type example.com/modnames.Root is named base here but root in three"

func five(builder *strings.Builder) {}

func six(sb *strings.Builder) {}
