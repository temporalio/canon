package design

import (
	"slices"
	"strings"
)

type coreDirs struct {
	// CoreDirs lists the path segment sequences that mark the core.
	CoreDirs []string `json:"core-dirs"`
}

func defaultCoreDirs() coreDirs {
	return coreDirs{CoreDirs: []string{"internal/domain"}}
}

func (s coreDirs) isCore(relative string) bool {
	path := "/" + relative + "/"
	return slices.ContainsFunc(s.CoreDirs, func(dir string) bool {
		dir = strings.Trim(dir, "/")
		return dir != "" && strings.Contains(path, "/"+dir+"/")
	})
}
