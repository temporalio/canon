package tables

func sum() int {
	total := 0
	cases := []int{1, 2}
	for _, tc := range cases {
		total += tc
	}
	return total
}
