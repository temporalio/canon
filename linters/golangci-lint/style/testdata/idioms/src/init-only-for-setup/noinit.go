package noinit

import (
	"flag"
	"os"
	"strings"
)

func init() {}

type T struct{}

func (T) init() {}

var x = 1

var (
	caData   string
	keyData  string
	settings struct{ name string }
	plugins  = map[string]int{}
	name     *string
)

// The values belong in the declarations.
func init() { // want `init only assigns package-level variables; initialize them in their declarations`
	caData = readFile("ca.crt")
	keyData, x = readFile("key"), 2
}

func readFile(name string) string { return strings.ToUpper(name) }

// Registration and flags are what Effective Go shows init doing.
func init() {
	register("postgres", 1)
	name = flag.String("name", "", "the name")
}

func register(name string, value int) { plugins[name] = value }

// Repairing program state needs a branch.
func init() {
	if caData == "" {
		caData = os.Getenv("CA")
	}
}

func init() {
	settings.name = "x"
}

func init() {
	plugins["a"] = 1
}

func init() {
	local := 1
	_ = local
}

func init() {
	var local int
	local = 2
	_ = local
}

func init() {
	caData += "x"
}

func init() {
	_ = 3
}
