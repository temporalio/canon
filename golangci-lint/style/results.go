package style

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

func namedResults(results *ast.FieldList) bool {
	if results == nil {
		return false
	}
	for _, field := range results.List {
		for _, name := range field.Names {
			if name.Name != underscore {
				return true
			}
		}
	}
	return false
}

func checkNamedResults(pass *analysis.Pass) {
	for _, function := range syntax.FunctionsWithBodies(pass) {
		results := function.Signature.Results
		if !namedResults(results) || repeatsType(pass.TypesInfo, results) || defers(function.Body) ||
			documentsMeaning(pass.TypesInfo, function.Name, results) {
			continue
		}
		pass.Reportf(results.Pos(), "name results only to tell apart results of the same type or for a deferred function to set them")
	}
}

// documentsMeaning reports whether a result's name says what its type
// cannot: the type is a basic type, such as bool or int, or a function type,
// whose meaning is not clear from the type, and the name is a word, not a
// one-letter placeholder, that the function's name does not already say,
// as in ExecuteTask() (taskDropped bool, err error) but not
// IsValid() (valid bool). Code Review Comments allows names "if the meaning
// of a result isn't clear from context".
func documentsMeaning(info *types.Info, functionName string, results *ast.FieldList) bool {
	for _, field := range results.List {
		switch info.TypeOf(field.Type).(type) {
		case *types.Basic, *types.Signature:
		default:
			continue
		}
		for _, name := range field.Names {
			if utf8.RuneCountInString(name.Name) > 1 && !strings.Contains(strings.ToLower(functionName), strings.ToLower(name.Name)) {
				return true
			}
		}
	}
	return false
}

func repeatsType(info *types.Info, results *ast.FieldList) bool {
	var seen []types.Type
	for _, field := range results.List {
		resultType := info.TypeOf(field.Type)
		for range field.Names {
			for _, earlier := range seen {
				if types.Identical(earlier, resultType) {
					return true
				}
			}
			seen = append(seen, resultType)
		}
	}
	return false
}

func defers(body *ast.BlockStmt) bool {
	found := false
	syntax.InspectBody(body, func(node ast.Node) {
		_, isDefer := node.(*ast.DeferStmt)
		found = found || isDefer
	})
	return found
}
