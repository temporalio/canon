package literals

// Package-level variables name their value, as constants do: goconst does
// not count them.
var (
	first  = "declared"
	second = "declared"
	third  = "declared"
)

func contexts(s string, values map[string]string) string {
	var local = "local var"
	var other = "local var"
	var more = "local var"
	_, _, _ = local, other, more
	_ = "x" + "prefixed" + s
	_ = "x" + "prefixed" + s
	_ = ("parenthesized")
	_ = ("parenthesized")
	_ = ("parenthesized")
	if s == "compared" || s != "compared" || "compared" == s { // want `string "compared" appears 3 times; declare a constant`
		return s
	}
	if s > "ordered" || s < "ordered" || s >= "ordered" {
		return s
	}
	switch s {
	case "cased", "other": // want `string "cased" appears 3 times; declare a constant`
	}
	switch s {
	case "cased":
	}
	switch s {
	case "cased":
	}
	values["key"] = "value"                                 // want `string "value" appears 3 times; declare a constant`
	_ = map[string]string{"key": "value", "keyed": "value"} // want `string "key" appears 3 times; declare a constant`
	_ = map[string]string{"key": s}
	_ = map[string]string{"key": s}
	_ = "αβγ" // want `string "αβγ" appears 3 times; declare a constant`
	_ = "αβγ"
	_ = "αβγ"
	// Two runes in four bytes: too short.
	_ = "αβ"
	_ = "αβ"
	_ = "αβ"
	return "returned" + "returned" + "returned"
}
