package require

func True(t any, value bool) {}

// Equal asserts equality.
func Equal(t any, want, got any) {}

// Len asserts a length.
func Len(t any, object any, length int, msgAndArgs ...any) {}

// NoError asserts that err is nil.
func NoError(t any, err error, msgAndArgs ...any) {}

func FailNow(t any, failureMessage string, msgAndArgs ...any) {}

// Assertions asserts on a test it holds.
type Assertions struct{}

// Equal asserts equality.
func (*Assertions) Equal(want, got any, msgAndArgs ...any) {}

// True asserts that value is true.
func (*Assertions) True(value bool, msgAndArgs ...any) {}
