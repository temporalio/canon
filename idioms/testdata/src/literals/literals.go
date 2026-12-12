package literals

import "strings"

const (
	limit = 42
	label = "constant"
)

type tagged struct {
	Name string `json:"name"`
	Kind string `json:"name"`
	Size string `json:"name"`
}

func values(n int) (string, float64) {
	a := "repeated" // want `string "repeated" appears 3 times; declare a constant`
	b := "repeated"
	c := "repeated"
	d := "twice"
	e := "twice"
	f := ""
	g := ""
	h := ""
	_ = strings.Join([]string{a, b, c, d, e, f, g, h, label}, "")
	x := n * 7
	y := 2.5
	z := 3i
	w := -1 + 0 + 1 + limit
	v := 1.0
	_ = x + w
	_ = v
	_ = z
	return "", y
}

// Separators and punctuation shorter than three bytes are not shared values.
func separators(parts []string) []string {
	return []string{"/", "/", "/", "\n", "\n", "\n", "ab", "ab", "ab", "abc", "abc", "abc"} // want `string "abc" appears 3 times; declare a constant`
}
