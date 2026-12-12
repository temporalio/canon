package noinit

import "strings"

var first, second string

// The values belong in the declarations.
func init() { // want `init only assigns package-level variables; initialize them in their declarations`
	first = upper("a")
}

//nolint:gochecknoinits // kept beside the code it prepares
func init() {
	second = upper("b")
}

func upper(name string) string { return strings.ToUpper(name) }
