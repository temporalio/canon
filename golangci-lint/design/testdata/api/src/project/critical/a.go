package critical

// Key is important.
//
// lint:critical
type Key struct {
	Name string // want "Key is critical; make Name private and add an accessor that keeps it valid"
	n    int
}

type Open struct{ Name string }

// lint:critical
type Iface interface{}

type (
	// lint:critical
	Inner struct {
		Value int // want "Inner is critical; make Value private"
	}
	Other struct{ Value int }
)

var x = 1

func f() {}
