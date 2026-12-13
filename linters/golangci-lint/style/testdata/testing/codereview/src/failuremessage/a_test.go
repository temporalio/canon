package failuremessage

import (
	"errors"
	"testing"
)

func TestMessages(t *testing.T) {
	t.Error()         // want "failure message is empty"
	t.Error("failed") // want "failure message .failed. shows no values"
	t.Errorf("got %d", 1)
	t.Fatalf("bad %d", 1)
	t.Fatal(errors.New("x"))
	t.Errorf("value %v")
	t.Log("x")
	t.Error(1)
	var tb testing.TB = t
	tb.Fatal("broken") // want "failure message .broken. shows no values"
}

func TestStatedValues(t *testing.T) {
	t.Error("F(x) = false, want true")
	t.Error("F(x) = false")           // want "failure message .F.x. = false. shows no values"
	t.Error("want true before x = y") // want "failure message .want true before x = y. shows no values"
	t.Error("F(x)=false, want true")  // want "failure message .F.x.=false, want true. shows no values"
}

func TestTimeouts(t *testing.T) {
	done := make(chan int)
	timeout := make(chan struct{})
	select {
	case <-done:
	case <-timeout:
		t.Fatal("timed out waiting for the worker")
	}
	select {
	case <-done:
	default:
		t.Error("worker did not finish")
	}
	select {
	case value := <-done:
		t.Error("unexpected value") // want "failure message .unexpected value. shows no values"
		_ = value
	case done <- 1:
		t.Error("sent before the timeout")
	case <-timeout:
		if len(done) == 1 {
			t.Error("one") // want "failure message .one. shows no values"
		}
		t.Log("logged")
		_ = 1
	}
}

type builder struct{ events []int }

func (b *builder) HasEvents() bool        { return len(b.events) > 0 }
func (b *builder) HasEvent(id int) bool   { return id > 0 }
func (b *builder) Count() int             { return len(b.events) }
func (b *builder) Engine() *builder       { return b }
func (b *builder) Matches(other int) bool { return other == 0 }

// TestPredicates checks predicates: the message states the outcome that
// was wrong, and the condition has no other value to show.
func TestPredicates(t *testing.T) {
	b := &builder{}
	id := 3
	if b.HasEvents() {
		t.Error("empty builder has events")
	}
	if !b.HasEvent(98) {
		t.Errorf("could not find event 98")
	}
	if b.HasEvent(98) == false {
		t.Errorf("could not find event 98 again")
	}
	if true != b.HasEvent(98) {
		t.Errorf("could not find event 98 once more")
	}
	if b.Engine() == nil {
		t.Fatal("no engine")
	}
	if nil != b.Engine() && (b.HasEvents() || !b.HasEvents()) {
		t.Fatal("engine with or without events")
	}
	if b.HasEvent(id) {
		t.Error("found the event") // want "failure message .found the event. shows no values"
	}
	if b.Count() == 0 {
		t.Error("no events") // want "failure message .no events. shows no values"
	}
	if b.HasEvents() == b.Matches(1) {
		t.Error("events match") // want "failure message .events match. shows no values"
	}
	if b.HasEvents() && b.Count() > 1 {
		t.Error("too many events") // want "failure message .too many events. shows no values"
	}
	if -b.Count() < 0 {
		t.Error("negative") // want "failure message .negative. shows no values"
	}
	if ok := id > 1; ok {
		t.Error("ok") // want "failure message .ok. shows no values"
	}
	if b.HasEvents() {
		t.Log("has events")
	} else {
		t.Error("no events at all") // want "failure message .no events at all. shows no values"
	}
}

func (b *builder) HasAny(match func(int) bool) bool { return match(len(b.events)) }

// settings is a test's configuration read from its environment.
type settings struct{ dir string }

// checkImplied checks conditions that leave no value to show: a function
// argument has none a message could print, and a variable or field equal to
// a constant has the constant's value.
func checkImplied(t *testing.T, b *builder, dir string, s settings, threshold int) {
	isFirst := func(id int) bool { return id == 1 }
	if b.HasAny(isFirst) == false {
		t.Error("expected HasAny(isFirst) to return true, got false")
	}
	if dir == "" {
		t.Fatal("DIR must be set")
	}
	if s.dir == "" {
		t.Fatal("settings need a dir")
	}
	if "" == (dir) {
		t.Fatal("DIR is empty")
	}
	if dir != "" {
		t.Fatal("DIR is set") // want "failure message .DIR is set. shows no values"
	}
	if dir == errors.ErrUnsupported.Error() {
		t.Fatal("DIR unsupported") // want "failure message .DIR unsupported. shows no values"
	}
	if b.Count() == threshold {
		t.Fatal("at threshold") // want "failure message .at threshold. shows no values"
	}
	if b.events[0] == 1 {
		t.Fatal("first event") // want "failure message .first event. shows no values"
	}
	if threshold == maxEvents {
		t.Fatal("at the maximum")
	}
	if maxEvents == threshold+1 {
		t.Fatal("past the maximum") // want "failure message .past the maximum. shows no values"
	}
	if found := b.HasEvent(threshold); found == false {
		t.Fatal("not found") // want "failure message .not found. shows no values"
	}
	if maxEvents == 3 {
		t.Fatal("constant maximum") // want "failure message .constant maximum. shows no values"
	}
	if b.HasAny(b.HasEvent) && dir == "" {
		t.Error("method value without a dir")
	}
}

// maxEvents is the most events a builder holds.
const maxEvents = 3

// An emptiness check implies its got: nothing.
func TestEmpty(t *testing.T) {
	var batch []int
	if len(batch) < 1 {
		t.Error("event is missing from batch")
	}
	if len(batch) == 0 {
		t.Error("no events")
	}
	if 0 == len(batch) {
		t.Error("no events")
	}
	if len(batch) <= 0 {
		t.Error("no events")
	}
	if 1 > len(batch) {
		t.Error("no events")
	}
	if 0 >= len(batch) {
		t.Error("no events")
	}
	if len(batch) < 2 {
		t.Error("too few events") // want "failure message .too few events. shows no values"
	}
	if len(batch) <= 1 {
		t.Error("too few events") // want "failure message .too few events. shows no values"
	}
	if len(batch) > 0 {
		t.Error("events") // want "failure message .events. shows no values"
	}
	if len(batch) != 0 {
		t.Error("events") // want "failure message .events. shows no values"
	}
	if 2 > len(batch) {
		t.Error("too few events") // want "failure message .too few events. shows no values"
	}
	if cap(batch) < 1 {
		t.Error("no capacity") // want "failure message .no capacity. shows no values"
	}
	if len(batch) < len(batch[:0]) {
		t.Error("shrunk") // want "failure message .shrunk. shows no values"
	}
	n := 1
	if len(batch) < n {
		t.Error("too few") // want "failure message .too few. shows no values"
	}
}
