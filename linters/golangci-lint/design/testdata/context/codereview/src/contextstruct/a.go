package contextstruct

import (
	"context"
	"io"
	"time"

	"example.com/testdata/other"
)

type S struct {
	ctx             context.Context // want "do not store context.Context in struct field ctx"
	lifecycleCtx    context.Context
	context.Context // want "do not embed context.Context in a struct"
	other           int
	a, b            context.Context // want "field a" "field b"
}

// valueCopy decorates a context: it is a context, so it holds one.
type valueCopy struct {
	context.Context
	values context.Context
}

func (c *valueCopy) Value(key any) any { return c.values.Value(key) }

// Mock records the arguments of each call, the context among them.
type Mock struct {
	Calls []struct {
		Ctx  context.Context
		Name string
	}
	Nested struct {
		ctx context.Context // want "field ctx"
	}
}

func (m *Mock) Do(ctx context.Context, name string) {
	m.Calls = append(m.Calls, struct {
		Ctx  context.Context
		Name string
	}{Ctx: ctx, Name: name})
}

// Valuer has a Value method but is not a context, so it may not hold one.
type Valuer struct {
	ctx context.Context // want "field ctx"
}

func (v Valuer) Value(key any) any { return v.ctx.Value(key) }

// stream implements a standard library interface whose method needs the
// context and cannot take it as a parameter.
type stream struct {
	ctx  context.Context
	data []byte
}

func (s *stream) Read(p []byte) (int, error) {
	if err := s.ctx.Err(); err != nil {
		return 0, err
	}
	return copy(p, s.data), nil
}

var _ io.Reader = (*stream)(nil)

// store implements an interface of its own module, which it could change to
// take a ctx parameter instead.
type store struct {
	ctx context.Context // want "field ctx"
}

func (s store) Get(*other.Request) int {
	_ = s.ctx
	return 0
}

var _ other.Store = store{}

// plain reads its context in a method no interface fixes.
type plain struct {
	ctx context.Context // want "field ctx"
}

func (p plain) Read(int) error { return p.ctx.Err() }

func helper(p plain) error { return p.ctx.Err() }

// service owns the context its background loop runs under, cancelled by Stop.
type service struct {
	readyCtx    context.Context
	readyCancel context.CancelFunc
}

func (s *service) Start() {
	s.readyCtx, s.readyCancel = context.WithCancel(context.Background())
	go func() { <-s.readyCtx.Done() }()
}

func (s *service) Stop() { s.readyCancel() }

// dual derives detached shadow requests from the context it owns.
type dual struct {
	shadowCtx    context.Context
	shadowCancel context.CancelFunc
	timeout      time.Duration
}

func newDual() *dual {
	ctx, cancel := context.WithTimeout(withInfo(context.TODO()), time.Minute)
	return &dual{shadowCtx: ctx, shadowCancel: cancel, timeout: time.Second}
}

func withInfo(ctx context.Context) context.Context { return ctx }

// call keeps a context derived from its caller's: that is the caller's
// request, which a method parameter can carry.
type call struct {
	ctx    context.Context // want "field ctx"
	cancel context.CancelFunc
}

func newCall(parent context.Context) *call {
	ctx, cancel := context.WithCancel(parent)
	return &call{ctx: ctx, cancel: cancel}
}

// keeper stores a fresh context without the function that cancels it, or
// with a cancel function kept elsewhere.
type keeper struct {
	ctx  context.Context // want "field ctx"
	done context.Context // want "field done"
	stop context.Context // want "field stop"
}

func newKeeper() (*keeper, context.CancelFunc) {
	ctx, _ := context.WithCancel(context.Background())
	done, cancel := context.WithCancel(context.Background())
	k := &keeper{ctx: ctx, done: done}
	var stop context.CancelFunc
	k.stop, stop = context.WithCancel(context.Background())
	first, second := ctx, done
	_, _ = first, second
	pair := [2]context.Context{ctx, done}
	_ = pair
	defer stop()
	return k, cancel
}

// queued pairs a request with its own context on its way through a batcher.
type queued struct {
	ctx context.Context
	req int
}

func batch(items []queued, by map[string]queued, ch chan queued) {}

// job has a method that could take a ctx parameter instead.
type job struct {
	ctx context.Context // want "field ctx"
}

func (j job) Run() error { return j.ctx.Err() }

func jobs(all []job) {}
