package order

var (
	registered = register()
	callback   = func() { register() }
)

func Reset() {}

func register() int { return 1 } // want "helper register is used only by registered; place it directly after registered"

func Schedule() { _ = func() { wake() } }

func Wait() {}

func wake() {} // want "helper wake is used only by Schedule; place it directly after Schedule"

type Report struct{}

func (r Report) Write() {
	copy := r.format
	copy()
	r.format()
}

func (Report) format() {}

type Envelope[T any] struct{}

func SendEnvelope(e Envelope[int]) { _ = e.format }

func ReadEnvelope() {}

func (Envelope[T]) format() {} // want "helper format is used only by SendEnvelope; place it directly after SendEnvelope"

func Install() { _ = sharedAcrossFiles }

func Uninstall() {}

func sharedAcrossFiles() {} // want "helper sharedAcrossFiles is used only by Install; place it directly after Install"
