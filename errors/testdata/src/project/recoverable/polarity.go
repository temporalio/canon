package recoverable

import (
	"context"
	"errors"
	"log"
	"net"
)

// A guard that skips the branch on a recoverable error does not make a
// crash in it one for that error.
func guards(ctx context.Context, err error, reportingErrs []error, l logger) {
	if len(reportingErrs) > 0 && ctx.Err() == nil {
		log.Fatal(reportingErrs)
	}
	if !errors.Is(err, context.Canceled) {
		l.Fatal("x")
	}
	if err != context.Canceled {
		l.Fatal("x")
	}
	if err := ctx.Err(); err == nil {
		l.Fatal("x")
	}
	if _, ok := err.(net.Error); !ok {
		l.Fatal("x")
	}
	if err := ctx.Err(); len(reportingErrs) > 0 {
		_ = err
		l.Fatal("x")
	}
	if _ = ctx.Err(); func(x int) bool { return x > 0 }(1) {
		l.Fatal("x")
	}
	if x := len(reportingErrs); x > 0 {
		l.Fatal("x")
	}
	if ctx.Err() != nil {
		return
	} else {
		l.Fatal("x")
	}
}

// The branch that runs on the recoverable error is checked, whichever it
// is.
func branches(ctx context.Context, err error, reportingErrs []error, l logger) {
	if ctx.Err() == nil {
		return
	} else {
		l.Fatal("x") // want "recoverable operational error must be returned"
	}
	if !errors.Is(err, context.Canceled) {
		return
	} else if len(reportingErrs) > 0 {
		l.Fatal("x") // want "recoverable operational error must be returned"
	}
	if err == context.Canceled || len(reportingErrs) > 0 {
		l.Fatal("x") // want "recoverable operational error must be returned"
	}
	if len(reportingErrs) > 0 && !(ctx.Err() == nil) {
		l.Fatal("x") // want "recoverable operational error must be returned"
	}
	if nil != ctx.Err() {
		l.Fatal("x") // want "recoverable operational error must be returned"
	}
	if errors.Is(err, context.Canceled) {
		if ctx.Err() != nil {
			l.Fatal("x") // want "recoverable operational error must be returned"
		}
	}
	if len(reportingErrs) > -1 {
		l.Fatal("x")
	}
}
