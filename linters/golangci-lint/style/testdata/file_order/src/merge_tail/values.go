package merge_tail

var (
	x = 1
) //nolint:unused // kept

var y = 2 // want "var block belongs in the single var declaration"
