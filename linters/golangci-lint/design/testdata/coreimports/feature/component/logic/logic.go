package logic

import (
	"time"

	_ "example.org/project/shell" // want "imports example.org/project/shell, which is outside the core"
)

var _ = time.Sleep // References alone do not call the function.
var _ = time.Now() // want "calls time.Now"
