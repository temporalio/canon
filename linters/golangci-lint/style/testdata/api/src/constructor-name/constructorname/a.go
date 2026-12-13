package constructorname

import "context"

type Cache struct{}

func NewCache() *Cache { return nil }

func NewBufferedCache() Cache { return Cache{} }

func NewWriter() *Cache { return nil } // want "NewWriter returns Cache; name it NewWriterCache"

func NewNothing() {}

func NewCount() int { return 0 }

func newLower() *Cache { return nil }

func (r *Cache) NewChild() *Cache { return nil }

func Make() *Cache { return nil }

// node is unexported; its exported constructor names it in upper case.
type node struct{}

func NewNode() *node { return nil }

func NewNodeSuite() *nodeSuite { return nil }

type nodeSuite struct{}

func NewLeaf() *node { return nil } // want "NewLeaf returns node; name it NewLeafNode"

// constructorname is the package's eponymous type: New makes it.
type Constructorname struct{}

func New() *Constructorname { return nil }

// NewContextWithIntent returns another package's type: it constructs
// nothing of this package's.
func NewContextWithIntent(ctx context.Context) context.Context { return ctx }

func NewErr() error { return nil }

// RateBurst is an interface; NewRateBurst returns its implementation and is
// named for what it constructs.
type RateBurst interface{ Rate() float64 }

type RateBurstImpl struct{}

func (*RateBurstImpl) Rate() float64 { return 0 }

func NewRateBurst() *RateBurstImpl { return nil }

// Burst is an interface RateBurstImpl does not implement.
type Burst interface{ Burst() int }

func NewBurst() *RateBurstImpl { return nil } // want "NewBurst returns RateBurstImpl; name it NewRateBurstImpl"

// Count is a type, not an interface.
type Count int

func NewCountImpl() *RateBurstImpl { return nil } // want "NewCountImpl returns RateBurstImpl"

func NewMeter() *RateBurstImpl { return nil } // want "NewMeter returns RateBurstImpl"

var NewMeterVar = 1

// NewCacheWithDefaults is New<Type><Variant>.
func NewCacheWithDefaults() *Cache { return nil }

// NewCaches does not stop at a word boundary.
func NewCaches() *Cache { return nil } // want "NewCaches returns Cache; name it NewCachesCache"

// NewRateBurstWithPrometheus is New<Interface><Variant>.
func NewRateBurstWithPrometheus() *RateBurstImpl { return nil }

// NewRateBursty does not stop at a word boundary.
func NewRateBursty() *RateBurstImpl { return nil } // want "NewRateBursty returns RateBurstImpl"

// JSONPBEncoder is named by NewJSONPBIndentEncoder, a qualifier between its
// words.
type JSONPBEncoder struct{}

func NewJSONPBIndentEncoder() JSONPBEncoder { return JSONPBEncoder{} }

func NewEncoderJSONPB() JSONPBEncoder { return JSONPBEncoder{} } // want "NewEncoderJSONPB returns JSONPBEncoder"

func NewJSONPBEncoders() JSONPBEncoder { return JSONPBEncoder{} } // want "NewJSONPBEncoders returns JSONPBEncoder"

func NewJSONPBencoder() JSONPBEncoder { return JSONPBEncoder{} } // want "NewJSONPBencoder returns JSONPBEncoder"

// Base appears inside Baseline before it appears as a word of its own.
type Base struct{}

func NewDataBaselineBase() Base { return Base{} }

func NewDataBaseline() Base { return Base{} } // want "NewDataBaseline returns Base"

// Scheduler has a variant constructor that does not name it.
type Scheduler struct{}

func NewScheduler() *Scheduler { return nil }

func NewSentinel() *Scheduler { return nil } // want "NewSentinel returns Scheduler; name it NewSchedulerSentinel"

func NewSentinelScheduler() *Scheduler { return nil }

// V2Thing starts with a digit-bearing word.
type V2Thing struct{}

func NewV2Thing() V2Thing { return V2Thing{} }

// Stream is an interface: its constructors are named for the implementation
// they make, as cipher.NewCTR returns a Stream.
type Stream interface{ XORKeyStream() }

type ctr struct{}

func (ctr) XORKeyStream() {}

func NewCTR() Stream { return ctr{} }

func NewOFB() *Stream { return nil }

// Hasher is an interface alias's target: the result is still an interface.
type Hasher = Stream

func NewIEEE() Hasher { return ctr{} }

// Future is generic; ReadyFutureImpl[T] implements it, having its methods
// with the same number of parameters and results.
type Future[T any] interface {
	Get() (T, error)
	Ready() bool
}

type ReadyFutureImpl[T any] struct{ value T }

func (f *ReadyFutureImpl[T]) Get() (T, error) { return f.value, nil }
func (f *ReadyFutureImpl[T]) Ready() bool     { return true }

func NewReadyFuture[T any](value T) *ReadyFutureImpl[T] { return &ReadyFutureImpl[T]{value} }

// Settled is generic, but ReadyFutureImpl's Get has two results, not one.
type Settled[T any] interface {
	Get() T
}

func NewSettled[T any](value T) *ReadyFutureImpl[T] { return &ReadyFutureImpl[T]{value} } // want "NewSettled returns ReadyFutureImpl"

// RateBurstOf is generic; the non-generic RateBurstImpl implements it.
type RateBurstOf[T any] interface{ Rate() float64 }

func NewRateBurstOf() *RateBurstImpl { return nil }
