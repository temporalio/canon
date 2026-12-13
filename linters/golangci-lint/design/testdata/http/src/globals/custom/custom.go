package custom

import (
	"net/http"
	"regexp"
)

var (
	handlers = newHandlers()             // configured as immutable
	pattern  = regexp.MustCompile(`a`) // want "pattern is a package-level dependency"
)

func newHandlers() map[string]http.Handler { return map[string]http.Handler{} }

func use() { _, _ = handlers, pattern }
