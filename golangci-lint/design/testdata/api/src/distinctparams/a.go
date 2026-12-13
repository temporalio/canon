package distinctparams

import (
	"fmt"
	"sort"

	"distinctdep"
)

var _ = sort.Ints

type Store struct{}

type store struct{}

type Generic[T any] struct{}

type Map[K comparable, V any] struct{}

func Copy(to, from string) {} // want "adjacent parameters of Copy have the same type string; callers can swap them"

func Move(to string, from string) {} // want "adjacent parameters of Move have the same type string"

func Mixed(name string, count int, label string) {}

func (Store) Put(key, value []byte) {} // want "adjacent parameters of Put have the same type \\[\\]byte"

func (*Store) Get(key string) {}

func (store) Put(a, b int) {}

func copyHelper(a, b string) {}

func Unnamed(int, int) {} // want "adjacent parameters of Unnamed have the same type int"

func (Generic[T]) Swap(a, b T) {}

func (*Generic[T]) Pair(a, b T) {} // want "adjacent parameters of Pair"

func (Map[K, V]) Join(a, b K) {} // want "adjacent parameters of Join"

// Interfaces.

type Mutable interface {
	fmt.Stringer
	AddEvent(first, second int64, name string) // want "adjacent parameters of AddEvent have the same type int64"
	Remove(id int64)
	reset(a, b int)
}

type mutable interface {
	Add(a, b int)
}

type Container[T any] interface {
	Put(a, b T) // want "adjacent parameters of Put have the same type T"
}

type (
	Value  int
	Record struct{}
)

const Limit = 1

func Use() {
	type Local interface {
		Do(a, b int)
	}
	_ = Local(nil)
}

// MutableImpl implements Mutable with a value receiver: its signature is
// dictated.
type MutableImpl struct{}

func (MutableImpl) String() string                            { return "" }
func (MutableImpl) AddEvent(first, second int64, name string) {}
func (MutableImpl) Remove(id int64)                           {}
func (MutableImpl) reset(a, b int)                            {}

// PointerImpl implements Mutable with pointer receivers.
type PointerImpl struct{}

func (*PointerImpl) String() string                            { return "" }
func (*PointerImpl) AddEvent(first, second int64, name string) {}
func (*PointerImpl) Remove(id int64)                           {}
func (*PointerImpl) reset(a, b int)                            {}

// Partial does not implement Mutable: it lacks Remove.
type Partial struct{}

func (Partial) String() string                            { return "" }
func (Partial) AddEvent(first, second int64, name string) {} // want "adjacent parameters of AddEvent"
func (Partial) reset(a, b int)                            {}

// Box implements Container[int], a generic interface, which is not
// searched.
type Box struct{}

func (Box) Put(a, b int) {} // want "adjacent parameters of Put"

// Sorter implements sort.Interface, from an imported package.
type Sorter []int

func (s Sorter) Len() int           { return len(s) }
func (s Sorter) Less(i, j int) bool { return s[i] < s[j] }
func (s Sorter) Swap(i, j int)      {}

// Pairs does not implement sort.Interface: Less is order-sensitive.
type Pairs []int

func (p Pairs) Less(i, j int) bool { return p[i] < p[j] } // want "adjacent parameters of Less"
func (p Pairs) Swap(i, j int)      {}

// Shower implements an exported interface of an imported package.
type Shower struct{}

func (Shower) Show(a, b int) {}

var _ distinctdep.Shown = Shower{}

// Hider matches only an unexported interface of an imported package.
type Hider struct{}

func (Hider) Hide(a, b int) {} // want "adjacent parameters of Hide"

// Adder implements mutable, an unexported interface of this package.
type Adder struct{}

func (Adder) Add(a, b int) {}

// Interchangeable parameters.

type Thing struct{}

type TestingT interface{}

func Equal(a, b Thing) bool { return false }

func (Thing) Equals(a, b Thing) bool { return false }

func IsEqualItems(a, b []Thing) bool { return false }

func NotProtoEqual(t TestingT, expected, actual Thing) {}

func EqualWithin(a, b float64, tolerance, slack int) bool { return false } // want "adjacent parameters of EqualWithin have the same type int"

func AssertEqual(t TestingT, a, b, c Thing, label, detail string) {} // want "adjacent parameters of AssertEqual have the same type string"

func Equality(a, b Thing) bool { return false } // want "adjacent parameters of Equality"

func Max(a, b Thing) Thing { return a }

func MinTime(a, b int) int { return a }

func MaxKey(a, b int) bool { return false } // want "adjacent parameters of MaxKey"

func MinPair(a, b int) (int, int) { return a, b } // want "adjacent parameters of MinPair"

func Min(a, b, c int) int { return a } // want "adjacent parameters of Min" "adjacent parameters of Min"

func MinMixed(a int, b string) int { return a }

func SetMax(a, b int) int { return a } // want "adjacent parameters of SetMax"

func SwapItems(i, j int) {}

func SwapBack(i, j int) int { return i } // want "adjacent parameters of SwapBack"

func Compare(a, b Thing) int { return 0 } // want "adjacent parameters of Compare"

func Merge(into, from Thing) Thing { return into } // want "adjacent parameters of Merge"

// Predicate is combined with commutative operations, whose operands may be
// swapped.
type Predicate interface{ Test(int) bool }

func OrPredicates(a Predicate, b Predicate) Predicate { return a }

func AndPredicates(a, b Predicate) Predicate { return a }

func Union(a, b Thing) Thing { return a }

func IntersectSets(a, b Thing) Thing { return a }

func AddDurations(a, b int) int { return a + b }

func Xor(a, b bool) bool { return a != b }

// Order-sensitive operations stay flagged.
func SubtractDurations(a, b int) int { return a - b } // want "adjacent parameters of SubtractDurations"

func OrderBy(a, b Thing) Thing { return a } // want "adjacent parameters of OrderBy"

func OrPredicatesInto(a, b Predicate, into *Predicate) {} // want "adjacent parameters of OrPredicatesInto"
