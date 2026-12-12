package table

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMany(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	if add(1, 2) != 3 {
		t.Error("x")
	}
	if add(2, 2) != 4 {
		t.Error("x")
	}
	if add(3, 3) != 6 {
		t.Error("x")
	}
}

func TestDifferentShapes(t *testing.T) {
	if add(1, 2) != 3 {
		t.Error("x")
	}
	if sub(2, 2) != 0 {
		t.Error("x")
	}
	if got := add(3, 3); got != 6 {
		t.Error("x")
	}
	x := add(1, 1)
	y := -add(1, 1)
	_, _ = x, y
}

func TestFew(t *testing.T) {
	_ = add(add(1, 1), 1)
	_ = add(add(1, 1), 1)
}

func TestRepeatedWithoutNewInputs(t *testing.T) {
	_ = sub(add(1, 1), 1)
	_ = sub(add(1, 1), 1)
	_ = sub(add(1, 1), 1)
}

func TestOperators(t *testing.T) { // want `4 statements run the same logic on different literal inputs; make the test table-driven`
	var x int
	x = -add(1, 2)
	x = -add(2, 2)
	x = -add(3, 3)
	x = -add(4, 4)
	_ = x
}

func TestTesting(t *testing.T) {
	t.Log("a")
	t.Log("b")
	t.Log("c")
	_ = len("x")
	t.Run("a", func(t *testing.T) { _ = add(1, 1) })
	t.Run("b", func(t *testing.T) { _ = add(1, 1) })
	t.Run("c", func(t *testing.T) { _ = add(1, 1) })
}

func TestNone(t *testing.T) {}

func helper() {
	_ = add(1, 1)
	_ = add(1, 1)
	_ = add(1, 1)
}

func TestHelpers(t *testing.T) {
	if fixture() != 1 {
		t.Error("x")
	}
	if fixture() != 1 {
		t.Error("x")
	}
	if fixture() != 1 {
		t.Error("x")
	}
}

func fixture() int { return 1 }

func TestAssertionsOnOneResult(t *testing.T) {
	record := map[string]int{"a": 1, "b": 2, "c": 3}
	require.Equal(t, 1, record["a"])
	require.Equal(t, 2, record["b"])
	require.Equal(t, 3, record["c"])
}

// TestScenario observes one cache as Put calls change it: steps, not cases.
func TestScenario(t *testing.T) {
	cache := NewCache()
	cache.Put("a", "1")
	require.Equal(t, "1", cache.Get("a"))
	cache.Put("b", "2")
	require.Equal(t, "2", cache.Get("b"))
	cache.Put("c", "3")
	require.Equal(t, "3", cache.Get("c"))
}

func TestIndependentReads(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	cache := NewCache()
	other := NewCache()
	cache.Put("a", "1")
	require.Equal(t, "1", cache.Get("a"))
	other.Put("x", "y")
	require.Equal(t, "", cache.Get("b"))
	if add(1, 1) != 2 {
		t.Error("x")
	}
	require.Equal(t, "", cache.Get("c"))
	cache.Put("z", "1")
}

func TestMockExpectations(t *testing.T) {
	mock := &Mock{}
	mock.EXPECT().Fetch(1).Return(1)
	mock.EXPECT().Fetch(2).Return(2)
	mock.EXPECT().Fetch(3).Return(3)
}

func TestRecorderCalls(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	recorder := &Recorder{}
	recorder.Fetch(1).Return(1)
	recorder.Fetch(2).Return(2)
	recorder.Fetch(3).Return(3)
}

// TestSubtests runs different code in each subtest.
func TestSubtests(t *testing.T) {
	s := Suite{}
	s.Run("add", func() { _ = add(1, 1) })
	s.Run("sub", func() { _ = sub(1, 1) })
	s.Run("both", func() { _ = add(sub(1, 1), 1) })
}

func TestSameSubtests(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	s := Suite{}
	s.Run("one", func() { _ = add(1, 1) })
	s.Run("two", func() { _ = add(2, 1) })
	s.Run("three", func() { _ = add(3, 1) })
}

// TestObservations checks one value as it changes: the calls are identical
// and only the expected values differ.
func TestObservations(t *testing.T) {
	counter := &Counter{}
	clock := &Counter{}
	require.Equal(t, 0, counter.Load())
	clock.Advance(1)
	require.Equal(t, 0, counter.Load())
	clock.Advance(1)
	require.Equal(t, 1, counter.Load())
}

// TestChain feeds each step's result to the next.
func TestChain(t *testing.T) {
	var data []int
	data = apply(data, 1)
	data = apply(data, 2)
	data = apply(data, 3)
	require.Equal(t, 3, len(data))
}

// TestEvolvingExpectation changes the expected value between the steps.
func TestEvolvingExpectation(t *testing.T) {
	want := 1
	require.Equal(t, want, add(0, 1))
	want = 2
	require.Equal(t, want, add(1, 1))
	want = 3
	require.Equal(t, want, add(2, 1))
}

func TestIndependentAssignments(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	var got []int
	got = apply(nil, 1)
	got = apply(nil, 2)
	got = apply(nil, 3)
	_ = got
}

// TestSetup builds a counter's state, then checks it.
func TestSetup(t *testing.T) {
	m := &Counter{}
	m.Add(1, 1)
	m.Add(2, 2)
	m.Add(3, 3)
	require.Equal(t, 12, m.Sum())
}

func TestSettersUnobserved(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	m := &Counter{}
	other := &Counter{}
	m.Add(1, 1)
	m.Add(2, 2)
	m.Add(3, 3)
	require.Equal(t, 0, other.Sum())
}

func TestSettersOnMany(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	ms := []*Counter{{}, {}, {}}
	ms[0].Add(1, 1)
	ms[1].Add(2, 2)
	ms[2].Add(3, 3)
	require.Equal(t, 2, ms[0].Sum())
}

func TestBareCalls(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	ch := make(chan int, 1)
	ch <- 1
	<-ch
	add(1, 1)
	add(2, 2)
	add(3, 3)
	t.Log("done")
}

// TestRecordAndSnapshot records on a handler's counters between snapshots
// of a capture the handler started: one scenario, not independent cases.
func TestRecordAndSnapshot(t *testing.T) {
	handler := NewHandler()
	capture := handler.StartCapture()
	handler.Counter("counter").Record(1)
	handler.Counter("other").Record(2)
	require.Equal(t, 1, capture.Snapshot("counter"))
	handler.Counter("counter").Record(3)
	require.Equal(t, 2, capture.Snapshot("counter"))
}

// TestFieldsOfOnePayload checks different fields of one encoded payload:
// the keys pick results to look at, they are not inputs.
func TestFieldsOfOnePayload(t *testing.T) {
	f := Encode(Payload{Phase: "sent", Shard: 3})
	require.Equal(t, "sent", f["phase"].String())
	require.Equal(t, "3", f["shard"].String())
	require.Equal(t, "", f["run_id"].String())
}

func TestEncodeInputs(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	require.Equal(t, "sent", Encode(Payload{Phase: "sent"})["phase"].String())
	require.Equal(t, "done", Encode(Payload{Phase: "done"})["phase"].String())
	require.Equal(t, "lost", Encode(Payload{Phase: "lost"})["phase"].String())
}

// TestCounterAdd adds to one context's counter, then reads the sum: the
// adds build the state the read observes.
func TestCounterAdd(t *testing.T) {
	ctx := &Context{counters: map[string]int{}}
	name := "counter"
	CounterAdd(ctx, name, 100)
	CounterAdd(ctx, name, 20)
	CounterAdd(ctx, name, 3)
	require.Equal(t, 123, CounterGet(ctx, name))
}

func TestCounterAddUnobserved(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	ctx := &Context{counters: map[string]int{}}
	other := &Context{counters: map[string]int{}}
	name := "counter"
	CounterAdd(ctx, name, 100)
	CounterAdd(ctx, name, 20)
	CounterAdd(ctx, name, 3)
	require.Equal(t, 0, CounterGet(other, name))
}

// TestCounterAddSharedName shares only a string, which holds no state.
func TestCounterAddSharedName(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	name := "counter"
	CounterAdd(&Context{}, name, 100)
	CounterAdd(&Context{}, name, 20)
	CounterAdd(&Context{}, name, 3)
	require.Equal(t, 0, CounterGet(&Context{}, name))
}

type trackerSuite struct{ tracker *Tracker }

func (s *trackerSuite) assertMin(t *testing.T, want int) {
	t.Helper()
	if s.tracker.min != want {
		t.Errorf("min = %d, want %d", s.tracker.min, want)
	}
}

// TestCompletion checks the minimum as completions the tracker returned
// change it: one scenario, not independent cases.
func TestCompletion(t *testing.T) {
	s := &trackerSuite{tracker: &Tracker{}}
	done1 := s.tracker.Track(3)
	done2 := s.tracker.Track(2)
	s.assertMin(t, Key(2))
	done2(nil)
	s.assertMin(t, Key(3))
	done1(nil)
	s.assertMin(t, Key(3))
}

func TestCompletionUnrelated(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	s := &trackerSuite{tracker: &Tracker{}}
	other := func(error) {}
	s.assertMin(t, Key(2))
	other(nil)
	_ = len("x")
	s.assertMin(t, Key(3))
	func() {}()
	s.assertMin(t, Key(4))
}

// TestCumulative: each call adds to the count the previous one left.
func TestCumulative(t *testing.T) {
	c := &Tally{counts: map[string]int64{}}
	require.Equal(t, int64(1), c.GetPass("one", 1))
	require.Equal(t, int64(5), c.GetPass("one", 4))
	require.Equal(t, int64(35), c.GetPass("one", 30))
}

// TestPeeks: Peek changes nothing, so the reads are independent cases.
func TestPeeks(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	c := &Tally{counts: map[string]int64{"a": 1}}
	require.Equal(t, int64(1), c.Peek("a"))
	require.Equal(t, int64(0), c.Peek("b"))
	require.Equal(t, int64(0), c.Peek("c"))
}

// TestReleaseLifecycle observes a field between the releases.
func TestReleaseLifecycle(t *testing.T) {
	c := &Tally{}
	c.Slots = []string{"a", "b"}
	c.Release("c")
	require.Len(t, c.Slots, 2)
	c.Release("a")
	require.Len(t, c.Slots, 1)
	c.Release("b")
	require.Len(t, c.Slots, 0)
}

// TestReleaseUnobserved observes another value between the releases.
func TestReleaseUnobserved(t *testing.T) { // want `3 statements run the same logic on different literal inputs; make the test table-driven`
	c, other := &Tally{}, &Tally{}
	c.Release("c")
	require.Len(t, other.Slots, 0)
	c.Release("a")
	require.Len(t, other.Slots, 0)
	c.Release("b")
}

func TestSavedMockRecorder(t *testing.T) {
	mock := &Mock{}
	recorder := mock.EXPECT()
	recorder.Fetch(1).Return(1)
	recorder.Fetch(2).Return(2)
	recorder.Fetch(3).Return(3)
}

func TestOverwrittenMockRecorder(t *testing.T) { // want "3 statements run the same logic on different literal inputs"
	mock := &Mock{}
	recorder := mock.EXPECT()
	recorder, _ = realReceiver()
	recorder.Fetch(1).Return(1)
	recorder.Fetch(2).Return(2)
	recorder.Fetch(3).Return(3)
}

func TestSwappedMockRecorder(t *testing.T) {
	mock := &Mock{}
	recorder, other := mock.EXPECT(), &Recorder{}
	recorder, other = other, recorder
	other.Fetch(1).Return(1)
	other.Fetch(2).Return(2)
	other.Fetch(3).Return(3)
}

func TestDeclaredMockRecorder(t *testing.T) {
	mock := &Mock{}
	var recorder = mock.EXPECT()
	recorder.Fetch(1).Return(1)
	recorder.Fetch(2).Return(2)
	recorder.Fetch(3).Return(3)
}

func TestSetupBeforeFieldAssertion(t *testing.T) {
	counter := &Counter{}
	counter.Add(1, 1)
	counter.Add(2, 2)
	counter.Add(3, 3)
	require.Equal(t, 12, counter.n)
}

func TestSetupBeforeUnchangedFieldAssertion(t *testing.T) { // want "3 statements run the same logic on different literal inputs"
	counter := &Counter{label: "queue"}
	counter.Add(1, 1)
	counter.Add(2, 2)
	counter.Add(3, 3)
	require.Equal(t, "queue", counter.label)
}

type nestedCounter struct {
	*Counter
	n int
}

func TestSetupBeforePromotedFieldAssertion(t *testing.T) {
	counter := &nestedCounter{Counter: &Counter{}}
	counter.Add(1, 1)
	counter.Add(2, 2)
	counter.Add(3, 3)
	require.Equal(t, 12, counter.Counter.n)
}

func TestSetupBeforeShadowingFieldAssertion(t *testing.T) { // want "3 statements run the same logic on different literal inputs"
	counter := &nestedCounter{Counter: &Counter{}, n: 8}
	counter.Add(1, 1)
	counter.Add(2, 2)
	counter.Add(3, 3)
	require.Equal(t, 8, counter.n)
}

func TestSetupOnReceiverCopies(t *testing.T) { // want "3 statements run the same logic on different literal inputs"
	counter := &Counter{n: 8}
	counter.AddToCopy(1, 1)
	counter.AddToCopy(2, 2)
	counter.AddToCopy(3, 3)
	require.Equal(t, 8, counter.n)
}

func TestSetupBeforeReceiverReset(t *testing.T) { // want "3 statements run the same logic on different literal inputs"
	counter := &Counter{}
	counter.Add(1, 1)
	counter.Add(2, 2)
	counter.Add(3, 3)
	counter = &Counter{}
	require.Equal(t, 0, counter.n)
}

func TestSetupBeforeFieldReset(t *testing.T) { // want "3 statements run the same logic on different literal inputs"
	counter := &Counter{}
	counter.Add(1, 1)
	counter.Add(2, 2)
	counter.Add(3, 3)
	counter.n = 0
	require.Equal(t, 0, counter.n)
}

func TestIndependentCallsAfterMockSetup(t *testing.T) { // want "3 statements run the same logic on different literal inputs"
	mock := &Mock{}
	recorder := mock.EXPECT()
	recorder.Fetch(1).Return(1)
	require.Equal(t, 3, add(1, 2))
	require.Equal(t, 4, add(2, 2))
	require.Equal(t, 5, add(3, 2))
}
