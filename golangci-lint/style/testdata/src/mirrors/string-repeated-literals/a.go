package literals

func kept() []string {
	return []string{"kept", "kept", "kept"} // want `string "kept" appears 3 times; declare a constant`
}

func suppressed() []string {
	return []string{"quiet", "quiet", "quiet"} //nolint:goconst // three spellings of one flag
}
