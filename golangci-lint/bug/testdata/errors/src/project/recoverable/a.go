package recoverable

import (
	"context"
	"errors"
	"net"
	"os"
	"syscall"
)

type logger struct{}

func (logger) Fatal(string)  {}
func (logger) DPanic(string) {}
func (logger) Panicf(string) {}
func (logger) Info(string)   {}

func Dpanic() {}

func f(ctx context.Context, err error, l logger) {
	if errors.Is(err, context.Canceled) {
		panic(err) // want "recoverable operational error must be returned, not crash the process"
	}
	if ctx.Err() != nil {
		l.Fatal("x") // want "recoverable operational error must be returned"
	}
	if err := ctx.Err(); err != nil {
		l.DPanic("x") // want "recoverable operational error must be returned"
	}
	if errors.Is(err, syscall.ENOSPC) {
		return
	}
	if err != nil {
		panic(err)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		l.Info("x")
		func() {}()
	}
	if _, ok := err.(net.Error); ok {
		l.Panicf("x") // want "recoverable operational error must be returned"
	}
	if errors.Is(err, os.ErrDeadlineExceeded) {
		Dpanic() // want "recoverable operational error must be returned"
	}
}
