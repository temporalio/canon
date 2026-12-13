package repeatedshort

func path(a, b string) []string {
	return []string{a, "/", b, "/", a, "/"} // want `string "/" appears 3 times; declare a constant`
}
