package testing

import (
	"slices"
	"strings"
)

// hasPrefixAny reports whether s starts with any of the prefixes.
func hasPrefixAny(s string, prefixes ...string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(s, prefix) })
}

// space separates words.
const space = " "

// fatalName and fatalfName are the testing methods that end a test.
const fatalName = "Fatal"

const fatalfName = "Fatalf"

// errorName is the method of the error interface and a testing method
// that fails a test.
const errorName = "Error"

// wantWord names the expected value in a test failure message.
const wantWord = "want"

// Import paths the rules look for.
const testingPath = "testing"

// testFileSuffix ends the name of every test file.
const testFileSuffix = "_test.go"

// Strings the rules take apart paths and source with.
const slash = "/"

// File names and suffixes the rules look for.
const goSuffix = ".go"

const goTestFileSuffix = "_test.go"
