package convertloc

import (
	"context"
	"sync"
	"sync/atomic"

	"google.golang.org/protobuf/types/known/durationpb"

	v1 "project/api/convertloc/v1"
	other "project/api/types/v1"
	unversioned "project/protomsg"
)

type Status struct{ ID string }

func FromProto(p *v1.Status) (Status, error) { return Status{ID: p.Name}, nil } // want "move conversion FromProto to <component>/v1/convert.go"

func (s Status) ToProto() *v1.Status { return &v1.Status{Name: s.ID} } // want "move conversion ToProto"

func Helper(n int) int { return n }

func Nothing() {}

func Both(p *v1.Status) *v1.Status { return p }

// Handler serves RPCs: its methods take and return protos but convert
// nothing of its own.
type Handler struct{ client *Status }

func (h *Handler) Delete(req *v1.Status) (*v1.Status, error) { return &v1.Status{}, nil }

func (h *Handler) Current() *v1.Status { return h.cached() }

func (h *Handler) cached() *v1.Status { return nil }

func (s Status) ToPair() *v1.Pair { return &v1.Pair{A: int64(len(s.ID))} } // want "move conversion ToPair"

func (s Status) Unbuilt() *v1.Status {
	var out v1.Status
	_ = []int{1}
	return &out
}

func (s Status) WithParam(n int) *v1.Status { return &v1.Status{Name: s.ID} }

func FromStatus(s Status) *v1.Status { return &v1.Status{Name: s.ID} } // want "move conversion FromStatus"

// FromHandler returns a message it does not build.
func FromHandler(h *Handler) *v1.Status { return h.cached() }

// Unread builds a message without reading the value it takes.
func Unread(s Status) *v1.Status { return &v1.Status{} }

func FromProtoWithContext(ctx context.Context, p *v1.Status) (Status, error) { // want "move conversion FromProtoWithContext"
	return Status{ID: p.GetName()}, nil
}

func OnlyContext(ctx context.Context) Status { return Status{} }

// NewDurationTag builds a log tag: its key, not the message, comes first.
func NewDurationTag(key string, value *v1.Status) Status { return Status{ID: key + value.Name} }

// Parse parses strings into a message, using a type map.
func Parse(values map[string]string, typeMap *Status) (*v1.Status, error) { return &v1.Status{}, nil }

// Component serves a request with its own state.
type Component struct{ state Status }

func (c *Component) RecordHeartbeat(ctx Ctx, input Input) (*v1.Status, error) {
	return &v1.Status{}, nil
}

// Ctx is a framework's context, not context.Context.
type Ctx interface{ Done() }

// Input wraps a request.
type Input struct{ Request *v1.Status }

// Vars generates test values: WorkflowType builds a message from a value it
// computes, not from Vars' fields.
type Vars struct{ seed int }

func (v *Vars) WorkflowType() *v1.Status { return &v1.Status{Name: v.name()} }

func (v *Vars) name() string { return "w" }

func (Status) Anonymous() *v1.Status { return &v1.Status{} }

// Wrapper embeds a message; it is a Go type of its own, not a message.
type Wrapper struct{ *v1.Status }

func FromWrapper(w *Wrapper) Status { return Status{ID: w.Name} }

// FromOther reads another value's field, not the receiver's.
func (s Status) FromOther() *v1.Status {
	o := Status{ID: "x"}
	return &v1.Status{Name: o.ID}
}

// Cache holds messages whole: NewCacheValue stores them, converting nothing.
type Cache struct{ Info *v1.Status }

func NewCacheValue(info *v1.Status) Cache { return Cache{Info: info} }

// Options configure a poll; Poll returns the response of an RPC.
type Options struct{ Name string }

func Poll(ctx context.Context, opts *Options) (*v1.Status, error) { return rpc(ctx, opts.Name) }

func rpc(context.Context, string) (*v1.Status, error) { return nil, nil }

// State holds the persisted message; WorkflowType restructures it into
// another message rather than converting State's own data.
type State struct {
	info *v1.Status
	seen bool
}

func (s *State) WorkflowType() *v1.Pair { return &v1.Pair{A: s.info.Count} }

func (s *State) Seen() *v1.Pair { // want "move conversion Seen"
	if s.seen {
		return &v1.Pair{A: 1}
	}
	return &v1.Pair{}
}

// Manager guards its state with a mutex: Status reports on a component, and
// NewManager builds one, neither converting data.
type Manager struct {
	lock  sync.Mutex
	level int64
}

func (m *Manager) Status() *v1.Pair {
	m.lock.Lock()
	defer m.lock.Unlock()
	return &v1.Pair{A: m.level}
}

func NewManager(p *v1.Pair) *Manager { return &Manager{level: p.A} }

// Guarded keeps its mutex in an inlined mu struct, the component convention.
type Guarded struct {
	mu struct {
		sync.RWMutex
		level int64
	}
}

func (g *Guarded) Status() *v1.Pair { return &v1.Pair{A: g.mu.level} }

// Embedded embeds a struct holding a lifecycle context.
type Embedded struct {
	Lifecycle
	level int64
}

// Lifecycle holds a context.
type Lifecycle struct{ ctx context.Context }

func (e *Embedded) Status() *v1.Pair { return &v1.Pair{A: e.level} }

// Signals holds a channel.
type Signals struct {
	done  chan struct{}
	level int64
}

func (s *Signals) Status() *v1.Pair { return &v1.Pair{A: s.level} }

// Counter holds an atomic value.
type Counter struct{ n atomic.Int64 }

func (c *Counter) Status() *v1.Pair { return &v1.Pair{A: c.n.Load()} }

// Nested holds a plain data struct by name; it is data too.
type Nested struct {
	inner Inner
	level int64
}

// Holder holds, by value, a named struct with a mutex.
type Holder struct {
	guard Guarded
	level int64
}

func (h *Holder) Status() *v1.Pair { return &v1.Pair{A: h.level} }

// Inner is plain data.
type Inner struct{ n int64 }

func (n Nested) ToProto() *v1.Pair { return &v1.Pair{A: n.level} } // want "move conversion ToProto"

func FromPair(_ *v1.Pair) Status { return Status{} }

func Unnamed(*v1.Pair) Status { return Status{} }

// Timeout reads a well-known Duration, a value with a Go equivalent.
func Timeout(d *durationpb.Duration) Inner { return Inner{n: int64(d.AsDuration())} }

// AsDuration builds a well-known Duration from data.
func (i Inner) AsDuration() *durationpb.Duration { return &durationpb.Duration{Seconds: i.n} }

// TimerOf reports whether the message has a timer.
func TimerOf(p *v1.Pair) (Inner, bool) { return Inner{n: p.A}, p.A > 0 }

// FromOtherComponent converts another component's message: there is no
// convertloc/v1 holding it to move the conversion to.
func FromOtherComponent(p *other.Status) Status { return Status{ID: p.Name} }

// ToOtherComponent builds another component's message.
func (s Status) ToOtherComponent() *other.Status { return &other.Status{Name: s.ID} }

// FromUnversioned converts a message of a package that is no v<N>.
func FromUnversioned(p *unversioned.Message) Status { return Status{ID: p.Name} }

// Merged counts what applying the message changed: its result holds none of
// the message's data.
type Merged struct{ changed int }

func (s *Status) Apply(p *v1.Status) Merged {
	var result Merged
	for range p.GetName() {
		result.changed++
	}
	s.ID = p.Name
	return result
}

// Kept holds a message whole.
type Kept struct{ S *v1.Status }

// WrapStatus keeps the message rather than converting it.
func WrapStatus(p *v1.Status) Kept {
	_ = p.Name
	return Kept{S: p}
}
