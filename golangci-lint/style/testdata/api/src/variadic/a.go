package variadic

func sum(values []int) int { return 0 } // want "every call of sum passes a slice literal; make the last parameter variadic"

func join(parts []string) string { return "" }

func bytes(data []byte) {}

func spread(values ...int) {}

func never(values []int) {}

func empty() {}

func last(n int, names []string) {} // want "every call of last passes a slice literal"

// Exported functions may have callers in other packages that pass a slice
// they already hold, such as os.Args.
func RunTool(args []string) {}

// A function used as a value has calls the package cannot see.
func asValue(values []int) {}

type set struct{}

func (set) add(values []int) {} // want "every call of add passes a slice literal"

// remove has the name of a method of an interface, through which it could
// be called with any slice.
func (set) remove(values []int) {}

func (set) Exported(values []int) {}

type remover interface{ remove(values []int) }

func f() {
	_ = sum([]int{1})
	_ = sum([]int{2})
	parts := []string{"a"}
	_ = join([]string{"x"})
	_ = join(parts)
	bytes([]byte{1})
	spread(1, 2)
	last(1, []string{"a"})
	empty()
	RunTool([]string{"tool", "run"})
	asValue([]int{1})
	callback := asValue
	_ = callback
	var s set
	s.add([]int{1})
	s.remove([]int{1})
	s.Exported([]int{1})
	var r remover = s
	_ = r
}
