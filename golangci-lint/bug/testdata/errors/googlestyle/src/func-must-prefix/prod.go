package must

import (
	"net/http"
	"regexp"
	"strconv"
)

func handler(r *http.Request) int {
	return MustParse(r.FormValue("n")) // want `call MustParse only at package initialization or in tests`
}

// constantHandler parses a constant: the call takes no input, so it fails
// on every run or never.
func constantHandler(*http.Request) int {
	return MustParse("7")
}

type processor struct{ names []string }

type operation struct {
	name  string
	limit int
}

func newProcessor(name string) *processor { return &processor{names: []string{name}} }

func newOperation(op operation) *operation { return &op }

func (p *processor) MustRegister(name string, op *operation) {
	if name == "" || op == nil {
		panic("invalid registration")
	}
	p.names = append(p.names, name)
}

func (p *processor) Name() string { return p.names[0] }

func describe(name string) string { return name }

func (p *processor) newName() string { return p.names[0] }

const limit = 3

var shared = newProcessor("shared")

// newService registers constant operations on a fresh processor.
func newService() *processor {
	sp := newProcessor("service")
	sp.MustRegister("a", newOperation(operation{name: "a", limit: limit}))
	sp.MustRegister("b", &operation{"b", 1})
	sp.MustRegister(string("c"), nil)
	sp.MustRegister("d", newOperation(operation{}))
	sp.MustRegister(describe("d"), nil) // want `call MustRegister only at package initialization or in tests`
	var named = "e"
	sp.MustRegister(named, nil)
	_ = regexp.MustCompile(`^v\d+$`)
	_ = MustParse(strconv.Itoa(limit)) // want `call MustParse only at package initialization or in tests`
	_ = MustParse(sp.Name())           // want `call MustParse only at package initialization or in tests`
	return sp
}

// register takes its name and processor as input.
func register(name string, sp *processor, ops []operation, f func() string) {
	sp.MustRegister("a", nil)                         // want `call MustRegister only at package initialization or in tests`
	shared.MustRegister("a", nil)                     // want `call MustRegister only at package initialization or in tests`
	newProcessor(name).MustRegister("a", nil)         // want `call MustRegister only at package initialization or in tests`
	newProcessor("x").MustRegister(name, nil)         // want `call MustRegister only at package initialization or in tests`
	newProcessor("x").MustRegister("a", &ops[0])      // want `call MustRegister only at package initialization or in tests`
	newProcessor("x").MustRegister(f(), nil)          // want `call MustRegister only at package initialization or in tests`
	_ = MustParse(describe(sp.Name()))                // want `call MustParse only at package initialization or in tests`
	_ = MustParse(string(name))                       // want `call MustParse only at package initialization or in tests`
	_ = MustParse(map[string]string{"a": name}["a"])  // want `call MustParse only at package initialization or in tests`
	newProcessor("x").MustRegister(sp.newName(), nil) // want `call MustRegister only at package initialization or in tests`
	newProcessor("x").MustRegister(newProcessor("y").newName(), nil)
	local := newProcessor("x")
	local = sp
	local.MustRegister("a", nil) // want `call MustRegister only at package initialization or in tests`
	taken := newProcessor("x")
	keep(&taken)
	taken.MustRegister("a", nil) // want `call MustRegister only at package initialization or in tests`
	var unset *processor
	unset.MustRegister("a", nil) // want `call MustRegister only at package initialization or in tests`
	first, second := newProcessor("x"), newProcessor("y")
	first.MustRegister("a", nil)
	second.MustRegister("b", nil)
	many, _ := pair()
	many.MustRegister("a", nil) // want `call MustRegister only at package initialization or in tests`
	loop := newProcessor("x")
	loop = loop
	loop.MustRegister("a", nil) // want `call MustRegister only at package initialization or in tests`
	value := sp.Name
	_ = MustParse(describe(value())) // want `call MustParse only at package initialization or in tests`
	_ = newApplied(sp.Name)
	_ = MustParse(newApplied(label))
	_ = MustParse(newApplied(sp.Name)) // want `call MustParse only at package initialization or in tests`
}

func keep(**processor) {}

func pair() (*processor, error) { return newProcessor("p"), nil }

func newApplied(f func() string) string { return f() }

func label() string { return "label" }
