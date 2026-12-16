package merge_doc

//nolint:gochecknoglobals // These are registries by design.
var (
	registry = map[string]int{}
	aliases  = map[string]string{}
)

var fallback int // want "var block belongs in the single var declaration"
