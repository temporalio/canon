package typesimports

import (
	"fmt"

	_ "project/comp/server" // want "types.go must not import implementation package project/comp/server"
)

var _ = fmt.Sprint
