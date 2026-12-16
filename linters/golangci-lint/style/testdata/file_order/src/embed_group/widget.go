package embed_group

import _ "embed"

var ( // want "split this var declaration"
	//go:embed data.txt
	data          string
	defaultWidget Widget
)

type Widget int
