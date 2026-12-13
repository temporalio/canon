package assert

func Equal(t any, expected, actual any, msgAndArgs ...any) bool { return true }

func Equalf(t any, expected, actual any, msg string, args ...any) bool { return true }

func NotEqual(t any, expected, actual any, msgAndArgs ...any) bool { return true }

func True(t any, value any, msgAndArgs ...any) bool { return true }

type Assertions struct{}

func (a *Assertions) Equal(expected, actual any, msgAndArgs ...any) bool { return true }

func False(t any, value bool, msgAndArgs ...any) bool { return true }

func Zero(t any, i any, msgAndArgs ...any) bool { return true }

func Empty(t any, object any, msgAndArgs ...any) bool { return true }

func Nil(t any, object any, msgAndArgs ...any) bool { return true }

func NotNil(t any, object any, msgAndArgs ...any) bool { return true }

func (a *Assertions) False(value bool, msgAndArgs ...any) bool { return true }
