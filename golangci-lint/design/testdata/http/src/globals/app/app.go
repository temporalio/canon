package app

import (
	"database/sql"
	"errors"
	"html/template"
	"net/http"
	"reflect"
	re "regexp"

	"go.uber.org/fx"
	"regexp"
	texttemplate "text/template"
)

var db *sql.DB // want "db is a package-level dependency; put it on the application struct and inject it"

var errNotFound = errors.New("not found")

var _ http.Handler = http.NotFoundHandler()

var (
	count    int
	handlers map[string]http.Handler // want "handlers is a package-level dependency"
	fn       = func() {}             // want "fn is a package-level dependency"
	events   chan int                // want "events is a package-level dependency"
	names    []string
	clients  []*sql.DB                 // want "clients is a package-level dependency"
	nested   map[string][]http.Handler // want "nested is a package-level dependency"
	table    = map[string]struct{}{"a": {}}
	matrix   [][]string
	handler  http.Handler // want "handler is a package-level dependency"
)

const limit = 1

type server struct{}

func helper() {
	var local *sql.DB
	_ = local
}

var (
	pattern       = regexp.MustCompile(`^[a-z]+$`)
	posix         = regexp.MustCompilePOSIX(`^[a-z]+$`)
	renamed       = re.MustCompile(`^[0-9]+$`)
	parsed        = texttemplate.Must(texttemplate.New("t").Parse("{{.}}"))
	page          = template.Must(template.New("p").Parse("{{.}}"))
	wrapped       = compile(`^x$`)                    // want "wrapped is a package-level dependency"
	compiled      = regexp.MustCompile(`a`).Longest   // want "compiled is a package-level dependency"
	first, second = regexp.MustCompile(`a`), new(int) // want "second is a package-level dependency"
	method        = (&server{}).pattern()             // want "method is a package-level dependency"
	unpaired      *regexp.Regexp                      // want "unpaired is a package-level dependency"
)

var (
	module    = fx.Options(fx.Invoke(helper))
	named     = fx.Module("m", fx.Provide(helper), fx.Supply(1), fx.Decorate(helper), fx.Replace(1))
	logger    = fx.WithLogger(helper)
	populated = fx.Populate(new(int)) // want "populated is a package-level dependency"
)

func compile(expr string) *regexp.Regexp { return regexp.MustCompile(expr) }

func (s *server) pattern() *regexp.Regexp { return pattern }

func useImmutable() {
	_, _, _, _, _, _, _, _, _ = pattern, posix, renamed, parsed, page, wrapped, compiled, first, method
	_ = unpaired
	_, _, _, _, _, _, _ = clients, nested, table, matrix, module, named, logger
}

// Sorter is an interface whose implementations are plain values.
type Sorter interface{ Sort() }

type byDoc struct{ field string }

func (byDoc) Sort() {}

type node struct{ next *node }

var (
	docSorter  = []Sorter{byDoc{}} // a value fixed at compile time
	keyed      = map[string]Sorter{"doc": byDoc{field: "x"}, "nil": nil}
	pointed    = []*node{&node{}, {next: nil}}
	parenData  = ([]Sorter{(byDoc{})})
	built      = []Sorter{newSorter()}                  // want "built is a package-level dependency"
	referenced = []*sql.DB{db}                          // want "referenced is a package-level dependency"
	deref      = []*node{&*pointed[0]}                  // want "deref is a package-level dependency"
	negated    = []func() int{func() int { return -1 }} // want "negated is a package-level dependency"
	fromCall   = newSorter()                            // want "fromCall is a package-level dependency"
	direct     Sorter                                   // want "direct is a package-level dependency"
	typeOf     = reflect.TypeFor[Sorter]()
	typeOfPtr  = new(reflect.Type) // want "typeOfPtr is a package-level dependency"
)

func newSorter() Sorter { return byDoc{} }

// noopHandler is a null object: it holds no state.
type noopHandler struct{ none struct{} }

func (*noopHandler) ServeHTTP(http.ResponseWriter, *http.Request) {}

func newNoopHandler() *noopHandler { return &noopHandler{} }

type countingHandler struct{ hits int }

func (*countingHandler) ServeHTTP(http.ResponseWriter, *http.Request) {}

var (
	NoopHandler   http.Handler = newNoopHandler()
	valueNoop                  = &noopHandler{}
	countingNoop  http.Handler = &countingHandler{}             // want "countingNoop is a package-level dependency"
	interfaceNoop              = http.Handler(newNoopHandler()) // want "interfaceNoop is a package-level dependency"
	pointerToInt               = new(int)                       // want "pointerToInt is a package-level dependency"
)
