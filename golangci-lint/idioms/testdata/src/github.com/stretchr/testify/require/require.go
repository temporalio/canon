package require

func True(t any, value bool) {}

func Equal(t any, expected, actual any, msgAndArgs ...any) {}

func ErrorContains(t any, err error, contains string, msgAndArgs ...any) {}

// Assertions are assertions bound to a test.
type Assertions struct{}

func (*Assertions) Equal(expected, actual any, msgAndArgs ...any) {}

// Fail is a stub without the trailing message arguments.
func Fail(t any, failure string) {}
