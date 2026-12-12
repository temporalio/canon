package criticalsettings

type Named struct {
	Name string // want "Named is critical"
}

type Open struct{ Name string }
