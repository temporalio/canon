package pinned

import _ "embed"

type Text string

//go:embed data.txt
var Asset Text // want "var block belongs at the top"
