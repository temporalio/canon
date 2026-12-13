package synchronousapi

import "testing"

// Pool's goroutines end when the caller calls InitiateShutdown.
type Pool struct{ done chan struct{} }

func (p *Pool) TrySubmit() { go func() { <-p.done }() }

func (p *Pool) InitiateShutdown() { close(p.done) }

// Handle's goroutine ends when the caller calls Cancel.
type Handle struct{ done chan struct{} }

func (h *Handle) Go() *Handle { go func() { <-h.done }(); return h }

func (h *Handle) Cancel() { close(h.done) }

// Watcher only reports whether it stopped, which stops nothing.
type Watcher struct{ done chan struct{} }

func (w *Watcher) Watch() {
	go func() { <-w.done }() // want "exported Watch starts a goroutine"
}

func (w *Watcher) Stopped() bool { return false }

// StartServer stops its goroutine in the test's cleanup.
func StartServer(t testing.TB) {
	done := make(chan struct{})
	go func() { <-done }()
	t.Cleanup(func() { close(done) })
}

// StartCollector's goroutine ends with the test's context.
func StartCollector(tb testing.TB) {
	go func() { <-tb.Context().Done() }()
}

// StartUnbound takes a test handle but does not bind its goroutine to it.
func StartUnbound(t testing.TB) {
	go func() {}() // want "exported StartUnbound starts a goroutine"
	t.Helper()
}

// StartOther binds its goroutine to a handle that is not its parameter.
func StartOther(t testing.TB) {
	var other testing.TB
	go func() {}() // want "exported StartOther starts a goroutine"
	other.Cleanup(func() {})
	t.Helper()
}

// fakeCleanup takes an argument to its callback, so it is no test handle.
type fakeCleanup struct{}

func (fakeCleanup) Cleanup(func(int)) {}

func StartFake(t fakeCleanup) {
	go func() {}() // want "exported StartFake starts a goroutine"
	t.Cleanup(func(int) {})
}

// fakeResult's callback returns a value.
type fakeResult struct{}

func (fakeResult) Cleanup(func() error) {}

func StartResult(t fakeResult) {
	go func() {}() // want "exported StartResult starts a goroutine"
	t.Cleanup(func() error { return nil })
}

// fakeArity's Cleanup takes two arguments.
type fakeArity struct{}

func (fakeArity) Cleanup(func(), int) {}

func StartArity(t fakeArity) {
	go func() {}() // want "exported StartArity starts a goroutine"
	t.Cleanup(func() {}, 0)
}

// fakeValue's Cleanup takes a value, not a function.
type fakeValue struct{}

func (fakeValue) Cleanup(int) {}

func StartValue(t fakeValue) {
	go func() {}() // want "exported StartValue starts a goroutine"
	t.Cleanup(0)
}

// fakeField has a Cleanup field, not a method.
type fakeField struct{ Cleanup func(func()) }

func StartField(t fakeField) {
	go func() {}() // want "exported StartField starts a goroutine"
	t.Cleanup(func() {})
}

// StartSelector calls Cleanup on a field of its handle's owner.
type owner struct{ t testing.TB }

func StartSelector(o owner, t testing.TB) {
	go func() {}() // want "exported StartSelector starts a goroutine"
	o.t.Cleanup(func() {})
	t.Helper()
}
