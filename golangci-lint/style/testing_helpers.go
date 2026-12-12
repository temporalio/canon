package style

import (
	"slices"
	"strings"
)

// hasPrefixAny reports whether s starts with any of the prefixes.
func hasPrefixAny(s string, prefixes ...string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(s, prefix) })
}

// space separates words.
const testingSpace = " "

// fatalName and fatalfName are the testing methods that end a test.
const fatalName = "Fatal"

const fatalfName = "Fatalf"

// errorName is the method of the error interface and a testing method
// that fails a test.
const testingErrorName = "Error"

// wantWord names the expected value in a test failure message.
const wantWord = "want"

// Import paths the rules look for.
const testingTestingPath = "testing"

// testFileSuffix ends the name of every test file.
const testingTestFileSuffix = "_test.go"
