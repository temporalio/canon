package thing

import (
	"fmt"

	_ "project/api/types/v1"
	_ "project/comp" // want "project/api must not import project/comp without explicit approval"
)

var _ = fmt.Sprint
