package panicnotsupport

import _ "testingx"

type Logger struct{}

func (Logger) Fatal(string) {}

func run(l Logger) { panic("x") } // want "use the logger instead of panic"
