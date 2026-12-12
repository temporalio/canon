package chandir

// Worker is implemented by pool workers.
type Worker interface {
	Run(jobs chan int)
}

// Source is a generic interface whose method fixes its parameter.
type Source[T any] interface {
	Feed(items chan T)
}

type printer struct{ n int }

// Run implements Worker; its signature is fixed by Worker.
func (p *printer) Run(jobs chan int) {
	for j := range jobs {
		p.n += j
	}
}

// Drain implements no interface and is still flagged.
func (p *printer) Drain(jobs chan int) { // want `jobs is only received from; declare it <-chan`
	for j := range jobs {
		p.n += j
	}
}

type feeder[T any] struct{ last T }

// Feed implements the generic Source.
func (f *feeder[T]) Feed(items chan T) {
	for item := range items {
		f.last = item
	}
}

var _ Worker = (*printer)(nil)

var _ Source[int] = (*feeder[int])(nil)

// Handler is the shape callbacks take.
type Handler func(out chan string)

func emit(out chan string) { out <- "x" }

// Register uses emit as a Handler value, which fixes its signature.
func Register() Handler { return emit }

func shout(out chan string) { out <- "X" } // want `out is only sent on; declare it chan<-`

// Shout only calls shout, which leaves its signature its own.
func Shout(out chan string) {
	shout(out)
}
