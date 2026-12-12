package uncheckedclose

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func a(f *os.File, w *bufio.Writer, r *strings.Reader) error {
	f.Close()      // want "the error from Close can report lost writes"
	defer f.Sync() // want "the error from Sync can report lost writes"
	go w.Flush()   // want "the error from Flush can report lost writes"
	_ = f.Close()  // want "the error from Close can report lost writes"
	err := f.Close()
	io.NopCloser(r).Close()
	closeFile := f.Close
	_ = closeFile()
	f.Name()
	return err
}

type quiet struct{}

func (quiet) Close() {}

func (quiet) Write(p []byte) (int, error) { return len(p), nil }

func b(q quiet) {
	q.Close()
}

func c(f *os.File) []error {
	if err := f.Close(); err != nil {
		return nil
	}
	return []error{f.Close()}
}

type pointerWriter struct{}

func (*pointerWriter) Write(p []byte) (int, error) { return len(p), nil }

func (pointerWriter) Close() error { return nil }

func d(v pointerWriter) {
	v.Close() // want "the error from Close can report lost writes"
}

// A file opened only for reading has no writes to lose.
func readOnly(name string, flag int) {
	f, err := os.Open(name)
	if err != nil {
		return
	}
	defer f.Close()
	var g, h = os.Open(name)
	_ = h
	g.Close()
	r, _ := os.OpenFile(name, os.O_RDONLY, 0)
	_ = r.Close()
	cleanup := func() { _ = f.Close() }
	cleanup()
	w, _ := os.OpenFile(name, os.O_WRONLY|os.O_CREATE, 0o600)
	_, _ = w.WriteString("x")
	_ = w.Close() // want "the error from Close can report lost writes"
	v, _ := os.OpenFile(name, flag, 0)
	_, _ = v.WriteString("x")
	_ = v.Close() // want "the error from Close can report lost writes"
	both, _ := os.Open(name)
	both, _ = os.Create(name)
	_, _ = both.WriteString("x")
	_ = both.Close() // want "the error from Close can report lost writes"
	var none *os.File
	_ = none.Close() // want "the error from Close can report lost writes"
	paren := (os.Stdout)
	_ = paren.Close() // want "the error from Close can report lost writes"
	created := os.NewFile(0, name)
	_, _ = created.WriteString("x")
	_ = created.Close() // want "the error from Close can report lost writes"
}

var opened, _ = os.Open("x")

var closeOpened = func() { _ = opened.Close() } // want "the error from Close can report lost writes"

func closeGlobal() {
	_ = opened.Close() // want "the error from Close can report lost writes"
}

type holder struct{ f *os.File }

func (h holder) close() {
	_ = h.f.Close() // want "the error from Close can report lost writes"
}

var closedErr = opened.Close()

func closeLater() {
	_ = later.Close() // want "the error from Close can report lost writes"
}

var later, _ = os.Open("y")

func check(err error) {}

// A Close after a checked Sync, with no writes since, loses nothing.
func synced(name string, content string, use func()) {
	f, _ := os.CreateTemp(name, "stdin")
	_, _ = f.WriteString(content)
	check(f.Sync())
	_, _ = f.Seek(0, 0)
	orig := os.Stdin
	os.Stdin = f
	defer func() {
		os.Stdin = orig
		_ = f.Close()
	}()
	use()
}

func syncedThenWritten(name string) {
	g, _ := os.Create(name)
	if err := g.Sync(); err != nil {
		return
	}
	_, _ = g.WriteString("more")
	_ = g.Close() // want "the error from Close can report lost writes"
	h, _ := os.Create(name)
	check(h.Sync())
	io.WriteString(h, "more")
	_ = h.Close() // want "the error from Close can report lost writes"
	k, _ := os.Create(name)
	_, _ = k.WriteString("x")
	_ = k.Sync()  // want "the error from Sync can report lost writes"
	_ = k.Close() // want "the error from Close can report lost writes"
	m, _ := os.Create(name)
	_, _ = m.WriteString("x")
	other, _ := os.Create(name)
	check(other.Sync())
	_ = m.Close() // want "the error from Close can report lost writes"
	n, _ := os.Create(name)
	check(n.Sync())
	_ = n.Name()
	_ = n.Close()
	n.Sync() // want "the error from Sync can report lost writes"
}

var syncedGlobal, _ = os.Create("z")

func closeSyncedGlobal() {
	check(syncedGlobal.Sync())
	_ = syncedGlobal.Close()
}

type conn struct{}

func (*conn) Write(p []byte) (int, error) { return len(p), nil }

func (*conn) Close() error { return nil }

func (*conn) Flush() error { return nil }

func dial() (*conn, error) { return &conn{}, nil }

// A value nothing is written to has no writes to lose.
func handshake(given *conn) error {
	c, err := dial()
	if err != nil {
		return err
	}
	if c != nil && nil != c {
		_ = c.Close()
	}
	d, _ := dial()
	d, _ = dial()
	defer d.Flush()
	defer d.Close()
	_ = given.Close() // want "the error from Close can report lost writes"
	copied := given
	_ = copied.Close() // want "the error from Close can report lost writes"
	mixed, _ := dial()
	mixed = given
	_ = mixed.Close() // want "the error from Close can report lost writes"
	written, _ := dial()
	_, _ = written.Write(nil)
	_ = written.Close() // want "the error from Close can report lost writes"
	passed, _ := dial()
	use(passed)
	_ = passed.Close() // want "the error from Close can report lost writes"
	stored, _ := dial()
	var sink *conn
	sink = stored
	_ = sink
	_ = stored.Close() // want "the error from Close can report lost writes"
	ordered, _ := dial()
	_ = ordered.Close() // want "the error from Close can report lost writes"
	return ordered.closeAfter(nil)
}

func (c *conn) closeAfter(other *conn) error { return nil }

func use(c *conn) {}

// A close on a path that returns a failure has no write left to report: the
// operation has already failed. A close followed by a return of an error
// that may be nil, by a branch, or by nothing, is still flagged, and so is a
// deferred one, which runs on every path.
func failurePaths(f *os.File, r io.Reader, other error) (n int, failure error) {
	if _, err := io.Copy(f, r); err != nil {
		_ = f.Close()
		return 0, fmt.Errorf("copy: %w", err)
	}
	if _, err := io.Copy(f, r); err != nil && other == nil {
		f.Close()
		f.Name()
		return 0, err
	}
	if _, err := io.Copy(f, r); other == nil && err != nil {
		_ = f.Close()
		return 0, (errors.New("copy failed"))
	}
	if _, err := io.Copy(f, r); err != nil || other != nil {
		_ = f.Close() // want "the error from Close can report lost writes"
		return 0, err
	}
	if _, err := io.Copy(f, r); err == nil {
		_ = f.Close() // want "the error from Close can report lost writes"
		return 0, err
	}
	if other != nil {
		_ = f.Close() // want "the error from Close can report lost writes"
		return 0, wrap(other)
	}
	if other != nil {
		_ = f.Close() // want "the error from Close can report lost writes"
		if other == io.EOF {
			return 0, nil
		}
		return 0, other
	}
	if other != nil {
		defer f.Close() // want "the error from Close can report lost writes"
		return 0, other
	}
	if other != nil {
		_ = f.Close() // want "the error from Close can report lost writes"
		return pair()
	}
	if other != nil {
		_ = f.Close() // want "the error from Close can report lost writes"
		return
	}
	if other != nil {
		_ = f.Close() // want "the error from Close can report lost writes"
		return 0, nil
	}
	if count := 1; count > 0 {
		_ = f.Close() // want "the error from Close can report lost writes"
		return count, other
	}
	switch {
	case other != nil:
		_ = f.Close() // want "the error from Close can report lost writes"
	}
	if _ = f.Close(); other != nil { // want "the error from Close can report lost writes"
		return 0, other
	}
	_ = f.Close() // want "the error from Close can report lost writes"
	return 0, other
}

func wrap(err error) error { return err }

func pair() (int, error) { return 0, nil }

func failureWithoutResults(f *os.File) {
	_ = f.Close() // want "the error from Close can report lost writes"
	return
}

func tupleOpen(args func() (string, int, os.FileMode)) {
	f, err := os.OpenFile(args())
	if err == nil {
		_, _ = f.WriteString("updated")
		f.Close() // want "the error from Close can report lost writes"
	}
}
