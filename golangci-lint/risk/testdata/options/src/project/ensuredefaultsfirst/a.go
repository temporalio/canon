package ensuredefaultsfirst

import (
	"go.uber.org/fx"
	"rpc/worker"
	"strconv"
)

type CacheOptions struct {
	N  int
	Ch chan int
}

func (o *CacheOptions) ensureDefaults() {}

func (o *CacheOptions) other() {}

func use(o any) {}

func get(o *CacheOptions) *CacheOptions { return o }

func NewGood(o *CacheOptions) {
	o.ensureDefaults()
	_ = o.N
}

func NewNilReset(o *CacheOptions, x int) {
	_ = x
	if o == nil {
		o = &CacheOptions{}
	}
	o.ensureDefaults()
}

func NewBad(o *CacheOptions) { // want `call o.ensureDefaults\(\) before using o`
	_ = o.N
	o.ensureDefaults()
}

func NewNever(o *CacheOptions) {} // want `call o.ensureDefaults\(\) before using o`

func NewOther(o *CacheOptions) { // want `call o.ensureDefaults`
	o.other()
}

func NewValue(o CacheOptions) { // want `call o.ensureDefaults`
	use(o)
}

func NewElse(o *CacheOptions) { // want `call o.ensureDefaults`
	if o == nil {
		o = &CacheOptions{}
	} else {
		o.N = 1
	}
	o.ensureDefaults()
}

func NewInit(o *CacheOptions) { // want `call o.ensureDefaults`
	if x := 1; o == nil {
		_ = x
	}
	o.ensureDefaults()
}

func NewNotNil(o *CacheOptions) { // want `call o.ensureDefaults`
	if o != nil {
		return
	}
	o.ensureDefaults()
}

func NewCompare(o *CacheOptions, p *CacheOptions) { // want `call p.ensureDefaults`
	if p == nil {
	}
	o.ensureDefaults()
}

func NewField(o *CacheOptions) { // want `call o.ensureDefaults`
	if o.N == 0 {
		return
	}
}

func NewNotNilValue(o *CacheOptions, q *CacheOptions) { // want `call o.ensureDefaults` `call q.ensureDefaults`
	if o == q {
		return
	}
	q.ensureDefaults()
}

func NewAssign(o *CacheOptions) { // want `call o.ensureDefaults`
	f := o.ensureDefaults
	f()
}

func NewOwner(o *CacheOptions) { // want `call o.ensureDefaults`
	get(o).ensureDefaults()
}

func NewExpr(o *CacheOptions) { // want `call o.ensureDefaults`
	<-o.Ch
	o.ensureDefaults()
}

func NewOtherNil(o *CacheOptions, p *CacheOptions) { // want `call o.ensureDefaults` `call p.ensureDefaults`
	if p == nil {
		o.N = 1
	}
}

func NotNew(o *CacheOptions) {}

// NewForwarding delegates to another constructor taking the same options,
// which is checked in its place.
func NewForwarding(o *CacheOptions) {
	NewGood(o)
}

func NewForwardingTwice(o *CacheOptions, n int) {
	_ = n
	_ = NewGoodReturning(o, 1)
}

func NewGoodReturning(o *CacheOptions, n int) int {
	o.ensureDefaults()
	return n
}

func NewToHelper(o *CacheOptions) { // want `call o.ensureDefaults`
	use(o)
}

func NewToAny(o *CacheOptions) { // want `call o.ensureDefaults`
	NewAny(o)
}

func NewAny(x any) {}

func NewToLower(o *CacheOptions) { // want `call o.ensureDefaults`
	newLower(o)
}

func newLower(o *CacheOptions) {}

func NewToMismatch(o *CacheOptions) { // want `call o.ensureDefaults`
	NewTakesValue(*o)
}

func NewTakesValue(o CacheOptions) { // want `call o.ensureDefaults`
	_ = o.N
}

func NewForwardAndRead(o *CacheOptions) { // want `call o.ensureDefaults`
	NewGoodReturning(o, o.N)
}

func NewForwardTwiceOther(o *CacheOptions) { // want `call o.ensureDefaults`
	NewGood(get(o))
}

func NewToMethod(o *CacheOptions, r *CacheOptions) { // want `call o.ensureDefaults`
	r.ensureDefaults()
	r.NewFrom(o)
}

func (o *CacheOptions) NewFrom(p *CacheOptions) { p.ensureDefaults() }

func NewToValue(o *CacheOptions) { // want `call o.ensureDefaults`
	f := NewGood
	f(o)
}

// NewInjected takes a dependency bundle, not options.
func NewInjected(o InjectedOptions) {}

type InjectedOptions struct {
	fx.In
	N int
}

func NewToOtherPackage(o *CacheOptions) { // want `call o.ensureDefaults`
	_ = strconv.Itoa(len([]*CacheOptions{o}))
}

// NewWorkerWithOptions takes an SDK's options: this package cannot give
// them an ensureDefaults.
func NewWorkerWithOptions(queue string, o worker.Options) {
	o.Identity = queue
}

// QueueOptions has no ensureDefaults: options-ensure-defaults reports that,
// and there is nothing for its constructor to call.
type QueueOptions struct{ Size func() int }

func NewQueue(o *QueueOptions) { _ = o.Size() }

// FieldOptions has a field named ensureDefaults, not a method.
type FieldOptions struct{ ensureDefaults func() }

func NewFielded(o *FieldOptions) { o.ensureDefaults() }
