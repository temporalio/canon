package a

import (
	"fmt"

	"same/b" // want `same/a imports same/b from the same level of layer svc; packages in one layer must not import each other`
)

var Value = fmt.Sprint(b.Value)
