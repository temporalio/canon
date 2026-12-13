package globals

var counter int // want `package-level variable counter is modified at run time`

var config = map[string]int{} // want `package-level variable config is modified at run time`

var settings struct{ x int } // want `package-level variable settings is modified at run time`

var ptr *int // want `package-level variable ptr is modified at run time`

var addr int // want `package-level variable addr is modified at run time`

var incr int // want `package-level variable incr is modified at run time`

var readOnly = 5

var _ = readOnly

type S struct{ x int }

func getP() *S { return &S{} }

func f() {
	counter = 1
	counter += 1
	(counter) = 2
	config["a"] = 1
	settings.x = 2
	*ptr = 3
	_ = &addr
	incr++
	x := 1
	x = 2
	local := S{}
	local.x = 1
	getP().x = 1
	_ = &S{}
	_ = -readOnly
	_ = x
}

// retryPolicy is only referenced by address from another initializer.
var retryPolicy = S{x: 1}

var options = struct{ policy *S }{policy: &retryPolicy}

var _ = options

var hook int // want `package-level variable hook is modified at run time`

var setHook = func() { hook = 1 }

func declared()

// fixture is assigned once, by init, and only read afterwards.
var fixture string

var _ = fixture

func init() {
	fixture = "data"
}

var late int // want `package-level variable late is modified at run time`

var lateHook func()

var _ = lateHook

func init() {
	lateHook = func() { late = 1 }
}

var both int // want `package-level variable both is modified at run time`

func init() { both = 1 }

func reset() { both = 0 }

type R struct{}

var methodSet int // want `package-level variable methodSet is modified at run time`

func (R) init() { methodSet = 1 }
