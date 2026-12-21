package pricing

import (
	_ "example.org/project/shared/types"
	_ "example.org/project/sharedish" // want "imports example.org/project/sharedish, which is outside the core"
)
