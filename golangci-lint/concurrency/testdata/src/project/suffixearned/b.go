package suffixearned

// TestLikeLocked is not in a test file, so go test does not run it.
func TestLikeLocked() {} // want "TestLikeLocked has a lock suffix but touches no field inside mu"

// limiter is called with its owner's lock held: syncLocked says so, and an
// implementation must keep the name.
type limiter interface {
	syncLocked(n int)
}

// fake implements limiter and has no mutex of its own.
type fake struct{ calls int }

func (f *fake) syncLocked(n int) { f.calls += n }

var _ limiter = (*fake)(nil)

// notImplementing has the method name but not the interface's signature.
type notImplementing struct{}

func (notImplementing) syncLocked() {} // want "syncLocked has a lock suffix but touches no field inside mu"

// emptyIface has no methods to implement.
type emptyIface interface{}

var _ emptyIface = notImplementing{}

func freeLocked() {} // want "freeLocked has a lock suffix but touches no field inside mu"
