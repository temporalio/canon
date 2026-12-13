package syntax

import (
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/rule"
)

// DefaultLogging lists the logging packages the rules recognize: the
// common logging libraries, and the Service repository's own
// foundation/logger, by its module-relative path.
func DefaultLogging() []string {
	return []string{
		"log",
		"log/slog",
		"go.uber.org/zap",
		"github.com/sirupsen/logrus",
		"github.com/rs/zerolog",
		"github.com/go-kit/log",
		"foundation/logger",
	}
}

func MatchesPackage(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

func RelativePackage(pass *analysis.Pass, path string) string {
	return rule.ImportPath(path).Within(ModulePath(pass))
}
