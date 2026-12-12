package nilargs

import (
	"context"
	"fmt"
)

type opts struct{}

// run gives nil a meaning for o (a default) and fn (skip), not for items or
// m, which it only uses.
func run(ctx context.Context, o *opts, items []int, m map[string]int, fn func(), err error, rest ...*opts) {
	if o == nil {
		o = &opts{}
	}
	if nil != fn {
		fn()
	}
	for range items {
	}
	_, _, _, _, _ = ctx, o, m, err, rest
}

// emit passes details through: a nil map is an empty one.
func emit(message string, details map[string]any) {
	fmt.Println(message, len(details))
}

// wrap passes h on to serve, which gives nil a meaning.
func wrap(h *opts) { serve("", h) }

func serve(addr string, h *opts) {
	if (h) == nil {
		h = &opts{}
	}
	_ = addr
}

// loop passes its parameter to itself and compares something else.
func loop(p *opts, q *opts) {
	loop(p, q)
	if q.ok() == false {
		return
	}
	other(q, q, p)
}

func other(p *opts, rest ...*opts) { _, _ = p, rest }

func (o *opts) ok() bool { return o != nil }

func record(errs ...error) {}

func f(ctx context.Context) {
	record(nil)
	record(nil, nil)
	run(ctx, nil, nil, nil, nil, nil)                                             // want "nil passed to run, which gives nil a meaning; make the API not need it" "nil passed to run"
	run(ctx, &opts{}, []int{}, map[string]int{}, func() {}, fmt.Errorf("x"), nil) // rest is variadic
	run(ctx, &opts{}, nil, nil, nil, nil, []*opts{}...)
	emit("x", nil)
	wrap(nil) // want "nil passed to wrap"
	loop(nil, nil)
	fmt.Println(nil)
	g := func(x *opts) {}
	g(nil)
}
