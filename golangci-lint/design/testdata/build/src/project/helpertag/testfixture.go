package helpertag // want "test helper file testfixture.go needs //go:build test_dep"

func fixture() int { return 1 }

func fixtureTwice() int { return fixture() + fixture() }

type local struct{ field int }

func (l local) value() int {
	inner := l.field
	return inner
}
