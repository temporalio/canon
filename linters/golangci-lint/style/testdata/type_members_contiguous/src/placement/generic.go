package placement

type Queue[T any] struct{}

func NewQueue[T any]() *Queue[T] { return nil }

var ready Queue[int]

var (
	pending = Queue[int]{}
	queued  = Queue[string]{}
)

func BuildQueue() Queue[int] { return ready } // want "declaration BuildQueue interrupts the members of Queue; move it before type Queue or after its last member"

func MustCheckQueue() {} // want "declaration MustCheckQueue interrupts the members of Queue; move it before type Queue or after its last member"

func NewResult() (bool, Queue[int]) { return false, ready } // want "declaration NewResult interrupts the members of Queue; move it before type Queue or after its last member"

type ReadyQueue = Queue[int] // want "declaration ReadyQueue interrupts the members of Queue; move it before type Queue or after its last member"

var pointer *Queue[int] // want "declaration pointer interrupts the members of Queue; move it before type Queue or after its last member"

var ( // want "declaration empty interrupts the members of Queue; move it before type Queue or after its last member"
	empty = Queue[int]{}
	size  = 0
)

const unknown = 0 // want "declaration unknown interrupts the members of Queue; move it before type Queue or after its last member"

func (*Queue[T]) Add(T) {}
