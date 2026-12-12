package consistentnames

// Values of a recursive type play structural roles: root, parent and node
// are different concepts.
type Node struct {
	Parent *Node
}

func handle(node *Node) {}

func apply(root *Node) {}

type Tree struct {
	Children map[string][]*Tree
}

func grow(tree Tree) {}

func prune(root Tree) {}

type Grid struct {
	Cells [4]Grid2
}

type Grid2 struct{}

func fill(grid Grid) {}

func clear(g Grid) {} // want "parameter of type consistentnames.Grid is named g here but grid in fill"

type Mode int

func setMode(mode Mode) {}

func getMode(m Mode) {} // want "parameter of type consistentnames.Mode is named m here but mode in setMode"
