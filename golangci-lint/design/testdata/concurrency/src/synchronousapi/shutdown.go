package synchronousapi

// shutdown closes its channel once.
type shutdown struct{ done chan struct{} }

func (s *shutdown) Shutdown()                 { close(s.done) }
func (s *shutdown) Channel() <-chan struct{}  { return s.done }
func (s *shutdown) After(int) <-chan struct{} { return s.done }

// Proxy waits on the channel of the value its goroutines shut down.
func Proxy() {
	stop := &shutdown{done: make(chan struct{})}
	go func() { defer stop.Shutdown() }()
	go func() { defer stop.Shutdown() }()
	<-stop.Channel()
}

// UnrelatedOwner waits on the channel of a value its goroutine does not use.
func UnrelatedOwner() {
	stop := &shutdown{done: make(chan struct{})}
	other := &shutdown{done: make(chan struct{})}
	go func() { defer other.Shutdown() }() // want "exported UnrelatedOwner starts a goroutine"
	<-stop.Channel()
}

// WithArgument receives from a method that takes arguments, which is not
// the value's own channel.
func WithArgument() {
	stop := &shutdown{done: make(chan struct{})}
	go func() { defer stop.Shutdown() }() // want "exported WithArgument starts a goroutine"
	<-stop.After(1)
}

// FromFunction receives from a channel a function, not a method, returns.
func FromFunction() {
	stop := &shutdown{done: make(chan struct{})}
	go func() { defer stop.Shutdown() }() // want "exported FromFunction starts a goroutine"
	<-channelOf(stop)
}

func channelOf(s *shutdown) <-chan struct{} { return s.done }

// Daemon gives its caller Stop to end the goroutine Start runs.
type Daemon struct{ done chan struct{} }

func (d *Daemon) Start() { go func() { <-d.done }() }

func (d *Daemon) Stop() { close(d.done) }

// Closer's goroutine ends when the caller calls Close.
type Closer struct{ done chan struct{} }

func (c Closer) Run() { go func() { <-c.done }() }

func (c Closer) Close() error { close(c.done); return nil }

// NewDaemon returns the value whose Stop ends its goroutine.
func NewDaemon() *Daemon {
	d := &Daemon{done: make(chan struct{})}
	go func() { <-d.done }()
	return d
}

// Stopper is an interface with a way to stop.
type Stopper interface{ Shutdown() }

func NewStopper() Stopper {
	s := &shutdown{done: make(chan struct{})}
	go func() { <-s.done }()
	return s
}

// Runner has a Stop field, not a method, so callers cannot stop it.
type Runner struct{ Stop func() }

func (r Runner) Run() {
	go func() {}() // want "exported Run starts a goroutine"
}

func NewCount() int {
	go func() {}() // want "exported NewCount starts a goroutine"
	return 0
}

// TrySubmit tells its goroutine to finish before it returns.
func TrySubmit(mu chan struct{}) bool {
	unlock := make(chan struct{})
	go func() {
		mu <- struct{}{}
		<-unlock
	}()
	defer close(unlock)
	return true
}

// DeferOther closes a channel its goroutine does not use.
func DeferOther(other chan int) {
	done := make(chan struct{})
	go func() { close(done) }() // want "exported DeferOther starts a goroutine"
	defer close(other)
}

// DeferCall defers a call that is not close.
func DeferCall() {
	done := make(chan struct{})
	go func() { close(done) }() // want "exported DeferCall starts a goroutine"
	defer println(done)
}

// DeferShadow defers a function named close that is not the builtin.
func DeferShadow() {
	done := make(chan struct{})
	close := func(chan struct{}) {}
	go func() { _ = done }() // want "exported DeferShadow starts a goroutine"
	defer close(done)
}
