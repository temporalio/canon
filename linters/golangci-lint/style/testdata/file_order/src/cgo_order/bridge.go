package cgo_order

// static const int answer = 42;
import "C"

func Exported() int { return int(C.answer) }

type Item int
