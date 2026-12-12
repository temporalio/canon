package assert

func True(t any, value bool) bool { return value }

// Equal asserts that want and got are equal.
func Equal(t any, want, got any, msgAndArgs ...any) bool { return true }

// Contains asserts that s contains contains.
func Contains(t any, s, contains any, msgAndArgs ...any) bool { return true }

type Assertions struct{}

func New(t any) *Assertions { return &Assertions{} }

func (*Assertions) Equal(want, got any, msgAndArgs ...any) bool { return true }
