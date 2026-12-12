package web

import (
	"strings"

	"app/api"       // want `foundation/web, in layer foundation, imports app/api from the higher layer app`
	"business/core" // want `foundation/web, in layer foundation, imports business/core from the higher layer business`
	"foundation/base"
)

var Value = strings.Repeat("x", api.Value+core.Value+base.Value)
