package compare

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"
)

func TestCompare(t *testing.T) {
	got, want := Plain{}, Plain{}
	m, n := &Message{}, &Message{}
	ok, x, y := true, 1, 2
	if !reflect.DeepEqual(got, want) { // want `compare with cmp.Equal or cmp.Diff; reflect.DeepEqual depends on unexported fields and other implementation details`
		t.Error("x")
	}
	if got.Name != want.Name || got.Age != want.Age { // want `compare the whole values with cmp.Diff instead of field by field`
		t.Error("x")
	}
	if (got.Name == want.Name) && (got.Age == want.Age) { // want `compare the whole values with cmp.Diff instead of field by field`
		t.Error("x")
	}
	if got.Name != want.Name {
		t.Error("x")
	}
	if got.Name != m.Name || x == y {
		t.Error("x")
	}
	if got.Name != want.Name || got.Age < want.Age {
		t.Error("x")
	}
	if ok {
		t.Error("x")
	}
	if got.Name == "x" && got.Age == want.Age {
		t.Error("x")
	}
	_ = cmp.Diff(m, n)            // want `compare protocol buffer messages with protocmp.Transform\(\)`
	_ = cmp.Equal(m, n, option()) // want `compare protocol buffer messages with protocmp.Transform\(\)`
	_ = cmp.Diff(m, n, protocmp.Transform())
	_ = cmp.Diff(got, want)
	_ = cmp.Equal(x, y)
	_ = len("x")
}

func option() cmp.Option { return nil }

// eventMatcher matches events by name and age only, on purpose.
type eventMatcher struct{ want Plain }

func (m eventMatcher) Matches(x any) bool {
	got, ok := x.(Plain)
	if !ok {
		return false
	}
	if got.Name != m.want.Name || got.Age != m.want.Age {
		return false
	}
	return reflect.DeepEqual(got, m.want) // want `compare with cmp.Equal or cmp.Diff; reflect.DeepEqual depends on unexported fields and other implementation details`
}

func (m eventMatcher) String() string { return m.want.Name }

type otherMatcher struct{ want Plain }

func (m otherMatcher) Matches(x Plain) bool {
	return !(x.Name != m.want.Name || x.Age != m.want.Age) // no if statement
}

func (m otherMatcher) Check(x any) bool {
	got, _ := x.(Plain)
	if got.Name != m.want.Name || got.Age != m.want.Age {
		return false
	}
	return true
}

func (m otherMatcher) Compare(x Plain) bool {
	if x.Name != m.want.Name || x.Age != m.want.Age {
		return false
	}
	return true
}

type wideMatcher struct{ want Plain }

func (m wideMatcher) Matches(x any, y any) bool {
	if m.want.Name != m.want.Name || m.want.Age != m.want.Age {
		return false
	}
	return x == y
}

type countMatcher struct{ want Plain }

func (m countMatcher) Matches(x any) int {
	if m.want.Name != m.want.Name || m.want.Age != m.want.Age {
		return 0
	}
	return 1
}

type typedMatcher struct{ want Plain }

func (m typedMatcher) Matches(x fmt.Stringer) bool {
	if m.want.Name != m.want.Name || m.want.Age != m.want.Age {
		return false
	}
	return x == nil
}

type pairMatcher struct{ want Plain }

func (m pairMatcher) Matches(x any) (bool, error) {
	if m.want.Name != m.want.Name || m.want.Age != m.want.Age {
		return false, nil
	}
	return x == nil, nil
}

func Matches(x any) bool {
	got, _ := x.(Plain)
	if got.Name != got.Name || got.Age != got.Age {
		return false
	}
	return true
}

type stringMatcher struct{ want Plain }

func (m stringMatcher) Matches(x any) string {
	if m.want.Name != m.want.Name || m.want.Age != m.want.Age {
		return ""
	}
	return "x"
}

func TestLookupMatcher(t *testing.T) {
	want := Plain{Name: "name", Age: 42}
	registerMatcher(func(got Plain) bool {
		if got.Name == want.Name && got.Age == want.Age {
			return true
		}
		return false
	})
}

func registerMatcher(func(Plain) bool) {}

func TestCompareInSubtest(t *testing.T) {
	t.Run("record", func(t *testing.T) {
		got, want := Plain{Name: "first"}, Plain{Name: "second"}
		if got.Name != want.Name || got.Age != want.Age { // want "compare the whole values with cmp.Diff"
			t.Fatalf("got %v, want %v", got, want)
		}
	})
}

func TestCompareWithRequireFailure(t *testing.T) {
	got, want := Plain{Name: "first"}, Plain{Name: "second"}
	if got.Name != want.Name || got.Age != want.Age { // want "compare the whole values with cmp.Diff"
		require.FailNow(t, "mismatch")
	}
}

func TestCompareWithFailureHelper(t *testing.T) {
	got, want := Plain{Name: "first"}, Plain{Name: "second"}
	if got.Name != want.Name || got.Age != want.Age { // want "compare the whole values with cmp.Diff"
		failComparison(t)
	}
}

func failComparison(t *testing.T) {
	t.Helper()
	t.Fatal("mismatch")
}
