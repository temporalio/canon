package floateq

// Arithmetic rounds, so its results are rarely exactly equal to anything.
func a(x, y float64, c complex128, i, j int, f float32) bool {
	return x+y == 0.3 || // want "rarely exactly equal"
		x*y != y || // want "rarely exactly equal"
		x == y/3 || // want "rarely exactly equal"
		x-y == 0 || // want "rarely exactly equal"
		0 == (x*y) || // want "rarely exactly equal"
		c*c == c || // want "rarely exactly equal"
		f == float32(x/y) || // want "rarely exactly equal"
		x*y != x*y ||
		1.5+1 == 2.5 ||
		x == 1.5+1 ||
		float64(i*j) == x ||
		i+j == 3 ||
		-x == y
}

type config struct{ threshold, ratio float64 }

// Values stored, passed or returned without arithmetic compare exactly as
// they were set: identity, change and sentinel tests.
func stored(c config, other config, rate func() float64, x, y float64, rps int, v any, z complex64) bool {
	return c.threshold == other.threshold ||
		c.ratio != x ||
		rate() != y ||
		float64(rps) != rate() ||
		x == y ||
		x != 0.1 ||
		v == 2.0 ||
		z == 2 ||
		(x) == float64(float32(y))
}

// A variable computed in the function is checked like the arithmetic.
func accumulated(weights []float64, scale float64) (bool, bool) {
	var total float64
	for _, w := range weights {
		total += w
	}
	share := scale / 3
	var ratio = float64(scale * 2)
	copied := scale
	plain := total
	return total == 1 || // want "rarely exactly equal"
			share != scale || // want "rarely exactly equal"
			ratio == scale || // want "rarely exactly equal"
			copied == scale ||
			plain == 1,
		total == 0 || 0.0 == share || ratio != 0
}

func updates(x float64) bool {
	product := 1.0
	product *= x
	difference := x
	difference -= 0.5
	quotient := x
	quotient /= 3
	return product == x || // want "rarely exactly equal"
		difference == x || // want "rarely exactly equal"
		quotient == x // want "rarely exactly equal"
}

type candidate struct{ rate, weight float64 }

// A sort comparator's tie-break compares exactly.
func less(a, b candidate, x, y float64) bool {
	if a.rate*a.weight != b.rate*b.weight {
		return a.rate*a.weight > b.rate*b.weight
	}
	if x/2 == y/2 {
		return false
	}
	return y/2 < x/2
}

func unordered(a, b candidate, x, y float64) bool {
	if a.rate*a.weight != b.rate*b.weight { // want "rarely exactly equal"
		return a.rate > x
	}
	return y <= b.rate || y == x*2 // want "rarely exactly equal"
}

var packageLevel = 1.5

var compared = packageLevel*2 == 2.5 // want "rarely exactly equal"

var plainCompared = packageLevel == 2.5

type limiter struct {
	rate    float64
	routing routing
}

type routing struct{ percentage float64 }

func pair() (float64, float64) { return 1, 2 }

// A test of whether a stored value changed compares exactly, even with a
// computed new value.
func (l *limiter) changed(scale float64) bool {
	oldRate := l.rate
	newRate := oldRate * scale
	if oldRate != newRate {
		l.rate = newRate
	}
	previous := l.routing.percentage
	percentage := scale * 100
	if previous != percentage {
		l.routing = routing{percentage: percentage}
	}
	return (previous) == percentage
}

func (l *limiter) notChanges(scale float64) bool {
	computed := l.rate * 2
	twice := l.rate
	twice = l.routing.percentage
	snapshot := l.rate
	l.rate, l.routing.percentage = pair()
	return computed != l.rate || // want "rarely exactly equal"
		twice != l.rate*scale || // want "rarely exactly equal"
		snapshot != l.routing.percentage*scale || // want "rarely exactly equal"
		snapshot != l.rate*2 // want "rarely exactly equal"
}
