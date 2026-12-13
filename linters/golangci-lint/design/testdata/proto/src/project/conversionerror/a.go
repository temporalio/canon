package conversionerror

import (
	"bytes"
	"context"

	"google.golang.org/protobuf/types/known/durationpb"

	v1 "project/api/types/v1"
)

type Status struct{ ID string }

type ID string

func FromProto(p *v1.Status) Status { return Status{ID: p.Name} } // want "FromProto converts a proto message; it must return an error too"

func FromGetter(p *v1.Status) Status { return Status{ID: p.GetName()} } // want "FromGetter converts a proto message"

// Poller keeps the request whole: it converts nothing.
type Poller struct{ request *v1.Status }

func (s *Status) Poll(p *v1.Status) *Poller { return &Poller{request: p} }

func Stores(id string, p *v1.Status, _ *v1.Status) *Poller { return &Poller{request: p} }

func ReadsOther(p *v1.Status, s Status) Status { return Status{ID: s.ID} }

func FromProtoChecked(p *v1.Status) (Status, error) { return Status{}, nil }

func ToProto(s Status) *v1.Status { return nil }

func Name(p *v1.Status) string { return "" }

func (s *Status) Merge(p *v1.Status) *Status { s.ID = p.Name; return s } // want "Merge converts a proto message"

func Copy(s Status) Status { return s }

func Nothing(p *v1.Status) {}

func Buffer(p *v1.Status) *bytes.Buffer { return nil }

func Ident(p *v1.Status) ID { return "" }

// Invoker is a component whose state is an embedded message; it is not a
// message itself.
type Invoker struct{ *v1.Status }

// Handler computes decisions from components.
type Handler struct{}

type result struct{ missed int }

func (h *Handler) process(invoker *Invoker) result { return result{missed: len(invoker.Name)} }

// NewTag builds a log tag: its key comes first, and the message is only the
// value it logs.
func NewTag(key string, value *v1.Status) Status { return Status{ID: key + value.GetName()} }

// Stats summarizes internal state, reading the message only for counts.
type Stats struct{ count int64 }

func statusOf(internal *Status, state *v1.Status) *Stats { return &Stats{count: state.Count} }

func FromProtoWithContext(ctx context.Context, p *v1.Status) Status { // want "FromProtoWithContext converts a proto message"
	return Status{ID: p.Name}
}

// Summarize projects a message into a struct of this package.
func Summarize(event *v1.Status) Stats { return Stats{count: event.GetSavedTime()} } // want "Summarize converts a proto message"

func (s *Status) Unnamed(*v1.Status) Status { return Status{} }

func OnlyContext(ctx context.Context) Status { return Status{} }

// Timeout reads a well-known Duration, a value with a Go equivalent.
func Timeout(d *durationpb.Duration) Stats { return Stats{count: int64(d.AsDuration())} }

// Lookup reports whether the message has a timer.
func Lookup(p *v1.Status) (Stats, bool) { return Stats{count: p.Count}, p.Count > 0 }

// Pairs returns two values, the last not a bool.
func Pairs(p *v1.Status) (Stats, int) { return Stats{count: p.Count}, 0 } // want "Pairs converts a proto message"

// Merged counts what applying the message changed: its result holds none of
// the message's data.
type Merged struct{ changed int }

func (s *Status) Apply(p *v1.Status) Merged {
	var result Merged
	for range p.GetName() {
		result.changed++
	}
	_ = p.Count
	s.ID = p.Name
	return result
}

// Through derives its result through variables.
func Through(p *v1.Status) Status { // want "Through converts a proto message"
	var name = p.Name
	for _, r := range name {
		_ = r
	}
	id := name
	return Status{ID: id}
}

// Named fills its named result and returns it bare.
func Named(p *v1.Status) (s Status) { // want "Named converts a proto message"
	s.ID = p.Name
	return
}

// NamedEmpty returns its named result bare without filling it from the
// message.
func NamedEmpty(p *v1.Status) (s Status) {
	_ = p.Name
	return
}

// Indexed copies the message into a map before building the result.
func Indexed(p *v1.Status) Stats { // want "Indexed converts a proto message"
	counts := map[string]int64{}
	counts["n"] = p.Count
	return Stats{count: counts["n"]}
}

// Pointed copies the message through a pointer.
func Pointed(p *v1.Status) Stats { // want "Pointed converts a proto message"
	out := new(Stats)
	(*out).count = p.Count
	return *out
}

// Fetched writes the message's data into what a call returns, not a
// variable, and returns a fresh value.
func Fetched(p *v1.Status) Stats {
	fetch().count = p.Count
	return Stats{}
}

func fetch() *Stats { return &Stats{} }

// Variant is a message's oneof, read through a type switch.
type Variant interface{ isVariant() }

type Failure struct{ Message string }

func (Failure) isVariant() {}

type Outcome struct {
	failure string
	kind    int
}

func (p *Holder) GetOutcome() Variant { return p.outcome }

// Holder is a message holding a oneof.
type Holder struct{ outcome Variant }

func (*Holder) ProtoReflect() any { return nil }

// Classify copies the oneof's data out through a type switch.
func Classify(p *Holder) Outcome { // want "Classify converts a proto message"
	switch t := p.GetOutcome().(type) {
	case Failure:
		return Outcome{failure: t.Message}
	default:
		return Outcome{kind: 1}
	}
}

// Kind reports only which variant the message holds.
func Kind(p *Holder) Outcome {
	switch p.GetOutcome().(type) {
	case Failure:
		return Outcome{kind: 2}
	}
	switch other := Variant(nil).(type) {
	case Failure:
		return Outcome{failure: other.Message}
	}
	return Outcome{}
}

// task carries the message it was built from, whole, with a priority read
// from it.
type task struct {
	event    *event
	priority int64
}

type event struct{ status *v1.Status }

// newTask wraps the message: it converts nothing.
func newTask(p *v1.Status) *task {
	return &task{event: &event{status: p}, priority: p.Count}
}

// wrapped holds the message as its only field.
type wrapped struct{ status *v1.Status }

func wrap(p *v1.Status) wrapped {
	_ = p.Name
	return wrapped{p}
}

// calculator holds the rules of a message as messages.
type calculator struct {
	assignment []*v1.Pair
	redirect   []*v1.Pair
	limit      int
}

// newCalculator keeps the message's rules as protos: it converts nothing.
func newCalculator(r *v1.Rules, limit int) *calculator {
	return &calculator{assignment: r.GetAssignment(), redirect: r.Redirect, limit: limit}
}

// outcome converts some of a message's data and keeps the rest.
type outcome struct {
	token string
	links []*v1.Pair
}

func classifyRules(r *v1.Rules) outcome { // want "classifyRules converts a proto message"
	return outcome{token: r.Token, links: r.Assignment}
}
