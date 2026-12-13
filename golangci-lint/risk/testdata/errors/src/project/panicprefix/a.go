package panicprefix

import _ "github.com/stretchr/testify/require"

type Logger struct{}

func (Logger) Fatal(string) {}

func stub(l Logger) { panic("x") }
