package globals

var counter int // want `package-level variable counter is modified at run time`

var other int //nolint:gochecknoglobals // a test hook

func f() {
	counter = 1
	other = 1
}
