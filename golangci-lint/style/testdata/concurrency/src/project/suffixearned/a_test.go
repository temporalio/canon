package suffixearned

import "testing"

// TestFieldSetLocked pins a set: Locked here is not about a mutex.
func TestFieldSetLocked(t *testing.T) {}

func BenchmarkSetLocked(b *testing.B) {}

func FuzzSetLocked(f *testing.F) {}

func helperLocked() {} // want "helperLocked has a lock suffix but touches no field inside mu"

func (x *c) TestMethodLocked() {} // want "TestMethodLocked has a lock suffix but touches no field inside mu"

// suite is a test suite: its runner calls its Test methods.
type suite struct{ t *testing.T }

func (s *suite) T() *testing.T { return s.t }

func (s *suite) TestEvictionWhenContextIsLocked() {}

func (s *suite) helperIsNowLocked() {} // want "helperIsNowLocked has a lock suffix but touches no field inside mu"
