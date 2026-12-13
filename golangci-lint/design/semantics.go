package design

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// receiverCounts tallies a type's methods by receiver kind.
type receiverCounts struct {
	values   int
	pointers int
}

// receiverBase returns the name of a receiver's base type and whether the
// receiver is a pointer.
func receiverBase(expr ast.Expr) (string, bool) {
	pointer := false
	if star, ok := expr.(*ast.StarExpr); ok {
		pointer = true
		expr = star.X
	}
	switch base := expr.(type) {
	case *ast.IndexExpr:
		expr = base.X
	case *ast.IndexListExpr:
		expr = base.X
	}
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return "", pointer
	}
	return ident.Name, pointer
}

// decodingMethods are the methods through which a value decodes itself, as
// encoding.TextUnmarshaler, encoding.BinaryUnmarshaler, json.Unmarshaler,
// xml.Unmarshaler, xml.UnmarshalerAttr, gob.GobDecoder and sql.Scanner
// declare them, and as YAML, TOML and protocol buffer code names them.
func decodingMethods() []string {
	return []string{
		"UnmarshalText", "UnmarshalBinary", "UnmarshalJSON", "UnmarshalXML", "UnmarshalXMLAttr",
		"UnmarshalYAML", "UnmarshalTOML", "Unmarshal", "GobDecode", "Scan",
	}
}

// isDecoding reports whether a method decodes into its receiver: it has a
// decoding method's name and returns only an error. Kennedy accepts pointer
// semantics for decoding even on a type that otherwise uses value
// semantics, as time.Time's UnmarshalJSON does.
func isDecoding(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	signature, _ := pass.TypesInfo.Defs[fn.Name].Type().(*types.Signature)
	results := signature.Results()
	return slices.Contains(decodingMethods(), fn.Name.Name) && results.Len() == 1 &&
		types.Identical(results.At(0).Type(), types.Universe.Lookup("error").Type())
}

func countReceivers(pass *analysis.Pass, files []*ast.File) map[string]*receiverCounts {
	counts := map[string]*receiverCounts{}
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil {
				continue
			}
			name, pointer := receiverBase(fn.Recv.List[0].Type)
			if pointer && isDecoding(pass, fn) {
				continue
			}
			count := counts[name]
			if count == nil {
				count = &receiverCounts{}
				counts[name] = count
			}
			if pointer {
				count.pointers++
			} else {
				count.values++
			}
		}
	}
	return counts
}

// semanticsDoc documents type-consistent-semantics.
const semanticsDoc = "each type uses value semantics or pointer semantics, never both\n\n" +
	"In non-generated files, flags a type declaration whose methods mix value and pointer " +
	"receivers, and a function without a receiver that returns a type by value when all its " +
	"methods have pointer receivers, or by pointer when all its methods have value receivers. " +
	"Types are matched by name within the package. A pointer-receiver method that decodes into " +
	"its receiver, named UnmarshalText, UnmarshalBinary, UnmarshalJSON, UnmarshalXML, " +
	"UnmarshalXMLAttr, UnmarshalYAML, UnmarshalTOML, Unmarshal, GobDecode or Scan and " +
	"returning only an error (as encoding.TextUnmarshaler or sql.Scanner declare them), is " +
	"not counted: Kennedy accepts pointer semantics for decoding on a value-semantics type, as " +
	"time.Time's UnmarshalJSON uses."

func newSemantics() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(semanticsID),
		Doc:  syntax.Cite(semanticsDoc, catalog(), semanticsID),
		Run: func(pass *analysis.Pass) (any, error) {
			files := syntax.Handwritten(pass.Files)
			counts := countReceivers(pass, files)
			for _, file := range files {
				ast.Inspect(file, func(node ast.Node) bool {
					switch node := node.(type) {
					case *ast.TypeSpec:
						if count := counts[node.Name.Name]; count != nil && count.values > 0 && count.pointers > 0 {
							pass.Reportf(node.Pos(), "methods of %s mix value and pointer receivers; pick one semantics", node.Name.Name)
						}
					case *ast.FuncDecl:
						checkConstructor(pass, node, counts)
					}
					return true
				})
			}
			return nil, nil
		},
	}
}

func checkConstructor(pass *analysis.Pass, fn *ast.FuncDecl, counts map[string]*receiverCounts) {
	if fn.Recv != nil || fn.Type.Results == nil {
		return
	}
	for _, result := range fn.Type.Results.List {
		name, pointer := receiverBase(result.Type)
		count := counts[name]
		if count == nil {
			continue
		}
		switch {
		case pointer && count.pointers == 0:
			pass.Reportf(result.Pos(), "%s returns *%s, but %s has only value receivers; return the value", fn.Name.Name, name, name)
		case !pointer && count.values == 0:
			pass.Reportf(result.Pos(), "%s returns %s by value, but %s has only pointer receivers; return a pointer", fn.Name.Name, name, name)
		}
	}
}
