package pinned

import _ "embed"

type Document struct{}

//go:embed data.txt
var data string // want "var block belongs at the top"
