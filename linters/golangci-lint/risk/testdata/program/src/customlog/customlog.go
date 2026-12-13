// Package customlog has a package-level Fatal, which is a logging
// package's only by configuration.
package customlog

// Fatal logs and ends the program.
func Fatal(string) {}

type Entry struct{}

func (Entry) Fatal(string) {}
