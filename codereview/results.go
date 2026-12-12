package codereview

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/types"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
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
	for _, function := range functionsWithBodies(pass) {
		results := function.signature.Results
		if !namedResults(results) || repeatsType(pass.TypesInfo, results) || defers(function.body) ||
			documentsMeaning(pass.TypesInfo, function.name, results) {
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
	inspectBody(body, func(node ast.Node) {
		_, isDefer := node.(*ast.DeferStmt)
		found = found || isDefer
	})
	return found
}

// resultRules describes the rules about results and returns.
func resultRules() []entry {
	return []entry{
		{
			info: rule.Info{ID: idNamedResults, Source: sourceReview, Class: rule.Style, Family: "api", Summary: "named results only where they document something"},
			how: "Flags named results of a function with a body unless two results have identical types, the body has " +
				"a defer statement, or a name documents a result whose meaning its type does not give: a result of a " +
				"basic type (bool, int, string and the like, not a named type) or of a function type, with a name of " +
				"more than one letter that the function's name does not contain, as in ExecuteTask() (taskDropped bool, " +
				"err error). Code Review Comments allows names when \"the meaning of a result isn't clear from context\"; " +
				"a one-letter name, or one the function's name already says, as in IsValid() (valid bool), documents nothing.",
			run: checkNamedResults,
		},
	}
}
