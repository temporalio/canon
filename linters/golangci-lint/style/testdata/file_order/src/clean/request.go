package clean

const batchSize = 10

var batch = createBatch()

type Request[S any] struct{}

var DefaultRequest Request[int]

func Open[S any]() *Request[S] { return nil }

func (r *Request[S]) Send() { r.prepare() }

func (r *Request[S]) prepare() { normalize() }

func normalize() {}

type status int

const (
	pending status = iota
	shipped
)

type (
	invoice struct{}
	Record  interface{ Save() }
)

func createBatch() []int { return make([]int, batchSize) }
