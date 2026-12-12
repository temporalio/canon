package sqlbuf

import "fmt"

// Buffer builds a SQL statement.
type Buffer struct{ b []byte }

// Myprintf is a printf wrapper of fmt.Appendf.
func (b *Buffer) Myprintf(format string, args ...any) { // want Myprintf:"builds text"
	b.b = fmt.Appendf(b.b, format, args...)
}

// Where wraps Myprintf, another wrapper.
func (b *Buffer) Where(prefix, format string, args ...interface{}) { // want Where:"builds text"
	b.b = append(b.b, prefix...)
	b.Myprintf(format, args...)
}

// Logf is a printf wrapper of fmt.Printf, whose output is for people.
func Logf(format string, args ...any) {
	fmt.Printf(format, args...)
}

// Lastf passes its format but not its arguments.
func Lastf(format string, args ...any) string {
	return fmt.Sprintf(format, len(args))
}

// Preconditionf builds an error message with fmt.Sprintf.
func Preconditionf(format string, args ...any) error { // want Preconditionf:"builds text"
	return fmt.Errorf("%s", fmt.Sprintf(format, args...))
}

func local(b *Buffer, name string) {
	b.Myprintf("'%s'", name)
	b.Where("WHERE ", "x = '%s'", name)
	Logf("'%s'", name) // want `use %q instead of quoting %s or %v by hand`
}
