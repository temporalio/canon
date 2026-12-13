package placement

type sample struct{}

type SampleMix struct{ Palette }

type mixer interface {
	Mix()
}
