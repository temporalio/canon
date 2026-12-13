package goroutineowner

import (
	"context"
	"sync"
	"testing"

	"example.com/goro"

	"project/ctxvars"
)

// Stop ends its lifecycle.
func (x *owner) Stop() {}

type owner struct {
	pool *goro.Pool
}

func (o *owner) work() {}

func (o *owner) start() {
	go o.work() // want "owner starts a goroutine but has no lifecycleCtx field"
}

func (o *owner) submit() {
	o.pool.Submit(o.work) // want "owner starts a goroutine but has no lifecycleCtx field"
}

type good struct {
	lifecycleCtx context.Context
}

func (g *good) work(ctx context.Context) {}

func (g *good) start() { go g.work(g.lifecycleCtx) }

func free() { go free() }

// suite is a test suite, like testify's: it is not a component, and its
// goroutines end with the test.
type suite struct{ t *testing.T }

func (s *suite) T() *testing.T { return s.t }

type embeddingSuite struct{ suite }

func (s *embeddingSuite) TestRace() { go free() }

// notSuites have a T method that is not a test suite's.
// Stop ends its lifecycle.
func (x *wrongResult) Stop() {}

type wrongResult struct{}

func (w *wrongResult) T() int { return 0 }

func (w *wrongResult) start() {
	go free() // want "wrongResult starts a goroutine but has no lifecycleCtx field"
}

// Stop ends its lifecycle.
func (x *withParams) Stop() {}

type withParams struct{}

func (w *withParams) T(int) *testing.T { return nil }

func (w *withParams) start() {
	go free() // want "withParams starts a goroutine but has no lifecycleCtx field"
}

// Stop ends its lifecycle.
func (x *otherT) Stop() {}

type otherT struct{}

func (o *otherT) T() *goro.Pool { return nil }

func (o *otherT) start() {
	go free() // want "otherT starts a goroutine but has no lifecycleCtx field"
}

// Stop ends its lifecycle.
func (x *builtinT) Stop() {}

type builtinT struct{}

func (b *builtinT) T() error { return nil }

func (b *builtinT) start() {
	go free() // want "builtinT starts a goroutine but has no lifecycleCtx field"
}

// Stop ends its lifecycle.
func (x *benchmark) Stop() {}

type benchmark struct{}

func (b *benchmark) T() *testing.B { return nil }

func (b *benchmark) start() {
	go free() // want "benchmark starts a goroutine but has no lifecycleCtx field"
}

// batcher starts its loop on demand and the loop ends by itself: it has no
// defined lifecycle to give the goroutine.
type batcher struct{ items chan int }

func (b *batcher) Add(n int) {
	go b.loop()
	b.items <- n
}

func (b *batcher) loop() {}

// closer, shutdowner and starter have lifecycles.
type closer struct{}

func (c *closer) Close() {}

func (c *closer) run() {
	go free() // want "closer starts a goroutine but has no lifecycleCtx field"
}

type shutdowner struct{}

func (s shutdowner) Shutdown() {}

func (s shutdowner) run() {
	go free() // want "shutdowner starts a goroutine but has no lifecycleCtx field"
}

type starter struct{}

func (s *starter) Start() {
	go free() // want "starter starts a goroutine but has no lifecycleCtx field"
}

// handler fans a request out and joins the goroutines before returning.
type handler struct{}

func (h *handler) Stop() {}

func (h *handler) Fetch(shards []int) {
	var wg sync.WaitGroup
	for range shards {
		wg.Add(1)
		go func() {
			defer wg.Done()
		}()
	}
	wg.Wait()
}

// Stream returns before its goroutines end: a waiter goroutine, not the
// method, waits for them.
func (h *handler) Stream(shards []int) chan int {
	var wg sync.WaitGroup
	out := make(chan int)
	for range shards {
		wg.Add(1)
		go func() { // want "handler starts a goroutine but has no lifecycleCtx field"
			defer wg.Done()
		}()
	}
	go func() { // want "handler starts a goroutine but has no lifecycleCtx field"
		wg.Wait()
		close(out)
	}()
	return out
}

// WaitFirst waits before it starts the goroutine.
func (h *handler) WaitFirst() {
	var wg sync.WaitGroup
	wg.Wait()
	go free() // want "handler starts a goroutine but has no lifecycleCtx field"
	h.other()
}

func (h *handler) other() {}

// backlog holds its lifecycle context under another name.
type backlog struct {
	tqCtx context.Context
	name  string
}

func (b *backlog) start() { go b.periodicSync() }

func (b *backlog) periodicSync() { <-b.tqCtx.Done() }

func (b *backlog) startUnbound() {
	go b.idle() // want "backlog starts a goroutine but has no lifecycleCtx field"
}

func (b *backlog) idle() { _ = b.name }

// reader runs under its owner's lifecycle context.
type reader struct{ owner *backlog }

func (r *reader) Start() { go r.pump(r.owner.tqCtx) }

func (r *reader) pump(ctx context.Context) {}

func (r *reader) StartLiteral() { go func() { <-r.owner.tqCtx.Done() }() }

func (r *reader) StartFree() {
	go free() // want "reader starts a goroutine but has no lifecycleCtx field"
}

// signal is not a struct; its lifecycle comes from its Stop method alone.
type signal func()

func (s signal) Stop() {}

func (s signal) fire() {
	go s() // want "signal starts a goroutine but has no lifecycleCtx field"
}

// counter is neither a struct nor a lifecycle component.
type counter int

func (c counter) bump() { go free() }

// scanner keeps its lifecycle context's cancel function, not the context.
type scanner struct {
	lifecycleCancel context.CancelFunc
	other           context.CancelFunc
	cancels         []context.CancelFunc
}

func (s *scanner) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	_ = cancel
	go s.run(ctx) // want "scanner starts a goroutine but has no lifecycleCtx field"
	base := context.WithValue(context.Background(), "k", 1)
	base, s.lifecycleCancel = context.WithCancel(base)
	scoped := context.WithValue(base, "k", 2)
	go s.run(scoped)
	go s.run(base)
	var plain context.Context
	plain, s.other = derive()
	go s.run(plain) // want "scanner starts a goroutine but has no lifecycleCtx field"
	var held context.Context
	held, s.cancels[0] = context.WithTimeout(base, 0)
	go s.run(held)
	_, s.other = context.WithCancel(base)
	values := map[string]context.Context{}
	found, ok := values["k"]
	_ = ok
	go s.run(found) // want "scanner starts a goroutine but has no lifecycleCtx field"
	var global context.Context
	global, ctxvars.Cancel = context.WithCancel(context.Background())
	go s.run(global) // want "scanner starts a goroutine but has no lifecycleCtx field"
	one, two := 1, 2
	_, _ = one, two
	go s.run(context.TODO()) // want "scanner starts a goroutine but has no lifecycleCtx field"
}

func (s *scanner) run(ctx context.Context) {}

func derive() (context.Context, context.CancelFunc) { return context.WithCancel(context.Background()) }

// anonymous has a lifecycle but no receiver name to derive from.
type anonymous struct{ cancel context.CancelFunc }

func (anonymous) Stop() {}

func (anonymous) start() {
	go free() // want "anonymous starts a goroutine but has no lifecycleCtx field"
}
