package multierror

type Error struct{}

func (*Error) Error() string { return "" }

func Append(err error, errs ...error) *Error {
	result, _ := err.(*Error)
	if result == nil {
		result = new(Error)
	}
	return result
}
