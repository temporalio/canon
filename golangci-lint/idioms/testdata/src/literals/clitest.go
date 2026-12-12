package literals

func flags() []string {
	return []string{"--pw", "a", "--pw", "b", "--pw", "c"} // want `string "--pw" appears 3 times; declare a constant`
}
