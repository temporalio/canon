package design

// testOnlyImports are the import path prefixes of packages only tests use,
// by default.
func testOnlyImports() []string {
	return []string{testingPackage, "github.com/stretchr/testify"}
}
