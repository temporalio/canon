package emptyslice

func other() []int { return nil }

func f() {
	a := []int{} // want "declare an empty slice with var s"
	b := []int{1}
	var c = []string{} // want "declare an empty slice with var s"
	d := map[string]int{}
	e := [0]int{}
	var g, h = []int{}, 5 // want "declare an empty slice with var s"
	j := ([]int{})        // want "declare an empty slice with var s"
	k := other()
	a = []int{}
	var i []int
	_, _, _, _, _, _, _, _, _, _ = a, b, c, d, e, g, h, j, k, i
}
