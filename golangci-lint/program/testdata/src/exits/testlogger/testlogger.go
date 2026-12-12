// Package testlogger has "logger" in its path; its TestingT is a test
// handle, not a logger, and its Fatalf fails a test.
package testlogger

type TestingT interface {
	Fatalf(format string, args ...any)
	FailNow()
}

func setUp(t TestingT, format string) {
	if format == "" {
		t.Fatalf("unknown log encoding %q", format)
	}
}

// TestLogger is a logger, whose Fatal is a logger's.
type TestLogger struct{}

func (*TestLogger) Fatal(string) {}

func stop(l *TestLogger) { l.Fatal("x") }

// unnamed calls Fatal on an unnamed interface, which no name marks as a
// logger.
func unnamed(handle interface{ Fatal() }) { handle.Fatal() }
