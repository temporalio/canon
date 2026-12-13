package table

func add(a, b int) int { return a + b }

func sub(a, b int) int { return a - b }

type Cache struct{ items map[string]string }

func NewCache() *Cache { return &Cache{items: map[string]string{}} }

func (c *Cache) Put(key, value string) { c.items[key] = value }

func (c *Cache) Get(key string) string { return c.items[key] }

type Mock struct{}

type Recorder struct{}

func (*Mock) EXPECT() *Recorder { return &Recorder{} }

func (*Recorder) Fetch(page int) *Recorder { return nil }

func (*Recorder) Return(value int) {}

func realReceiver() (*Recorder, error) { return &Recorder{}, nil }

type Suite struct{}

func (Suite) Run(name string, body func()) { body() }

type Counter struct {
	label string
	n     int
}

func (c *Counter) Load() int { return c.n }

func (c *Counter) Advance(by int) { c.n += by }

func (c *Counter) Add(a, b int) { c.n += a + b }

func (c *Counter) AddToCopy(a, b int) {
	snapshot := *c
	c = &snapshot
	c.n += a + b
}

func (c *Counter) Sum() int { return c.n }

func apply(data []int, value int) []int { return append(data, value) }

type Handler struct{ counts map[string]int }

func NewHandler() *Handler { return &Handler{counts: map[string]int{}} }

type Capture struct{ handler *Handler }

func (h *Handler) StartCapture() *Capture { return &Capture{handler: h} }

func (c *Capture) Snapshot(name string) int { return c.handler.counts[name] }

type Counter2 struct {
	handler *Handler
	name    string
}

func (h *Handler) Counter(name string) *Counter2 { return &Counter2{handler: h, name: name} }

func (c *Counter2) Record(int) { c.handler.counts[c.name]++ }

type Payload struct {
	Phase string
	Shard int
}

type Value string

func (v Value) String() string { return string(v) }

func Encode(p Payload) map[string]Value {
	return map[string]Value{"phase": Value(p.Phase), "shard": Value(rune('0' + p.Shard))}
}

type Tracker struct{ min int }

func (t *Tracker) Track(key int) func(error) {
	t.min = key
	return func(error) { t.min++ }
}

func Key(k int) int { return k }

type Context struct{ counters map[string]int }

func CounterAdd(ctx *Context, name string, delta int) { ctx.counters[name] += delta }

func CounterGet(ctx *Context, name string) int { return ctx.counters[name] }

// Tally counts passes per key.
type Tally struct {
	counts map[string]int64
	Slots  []string
}

// GetPass adds inc to key's count and returns the new count.
func (c *Tally) GetPass(key string, inc int64) int64 {
	c.counts[key] += inc
	return c.counts[key]
}

// Peek reads a count through a pointer receiver without changing it.
func (c *Tally) Peek(key string) int64 { return c.counts[key] }

// Release frees a slot.
func (c *Tally) Release(slot string) {
	for i, s := range c.Slots {
		if s == slot {
			c.Slots = append(c.Slots[:i], c.Slots[i+1:]...)
			return
		}
	}
}
