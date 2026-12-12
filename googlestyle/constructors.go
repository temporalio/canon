package googlestyle

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// constructorPrefix starts the name of an exported constructor.
const constructorPrefix = "New"

// constructorNameDoc explains what constructor-name flags.
const constructorNameDoc = "Flags an exported function named New<X> whose first result is a named type T declared in the " +
	"package when X does not name T. Effective Go: \"the function to make new instances of ring.Ring—which is the " +
	"definition of a constructor in Go—would normally be called NewRing\". X names T when T's words (MixedCaps words, an " +
	"initialism such as JSONPB kept whole), with T's first letter in upper case, appear in X in order, each at a word " +
	"boundary, so qualifiers may come before, after or between them: NewThing may return *thing, bufio.NewReaderSize " +
	"names a Reader and NewJSONPBIndentEncoder a JSONPBEncoder. A function named just New is not flagged when T's name " +
	"equals the package name, ignoring case, or T is the only type the package exports: \"since Ring is the only type " +
	"exported by the package, and since the package is called ring, it's called just New\". A constructor whose first " +
	"result is an interface is not flagged: Effective Go's constructors of an interface are named for the implementation " +
	"they make, as crc32.NewIEEE returns hash.Hash32 and cipher.NewCTR returns a Stream. Nor is New<X> returning an " +
	"implementation of an interface of the package that X names in the same way, as NewRateBurst returns " +
	"*RateBurstImpl and NewReadyFuture returns *ReadyFutureImpl[T], an implementation of the generic Future[T]: " +
	"it is named for what it constructs. A generic interface or result, whose instantiation is unknown, is " +
	"implemented when the result has each of the interface's methods with the same number of parameters and " +
	"results. A function returning another package's type, such as " +
	"context.Context, constructs nothing of this package's and is not flagged. If the canonical name already exists, " +
	"the rule suggests an available qualified name. The rule skips a suggestion when the canonical name repeats adjacent " +
	"words. Functions whose only uses in the analyzed package pass them to fx.Provide, directly or through an inline " +
	"fx.Annotate, are exempt when the immediate use of each call retains or passes on its option. Other packages can " +
	"still call an exported constructor or decide whether to install the option."

// constructorRules describes the rules about constructors.
func constructorRules() []entry {
	return []entry{
		{
			info:  rule.Info{ID: "constructor-name", Source: effectiveGo, Class: rule.Style, Family: "api", Summary: "a constructor of type T is named NewT, or New for the package's own type"},
			doc:   constructorNameDoc,
			check: checkConstructorName,
		},
	}
}

func checkConstructorName(pass *analysis.Pass) {
	providers := onlyFXProviders(pass)
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		if fn.Recv != nil || !fn.Name.IsExported() || !strings.HasPrefix(fn.Name.Name, constructorPrefix) {
			continue
		}
		result := firstResult(pass, fn.Type.Results)
		named := syntax.NamedOf(result)
		if named == nil || named.Obj().Pkg() != pass.Pkg || types.IsInterface(named) {
			continue
		}
		object := named.Obj()
		typeName := object.Name()
		exported := strings.ToUpper(typeName[:1]) + typeName[1:]
		eponymous := fn.Name.Name == constructorPrefix &&
			(strings.EqualFold(typeName, pass.Pkg.Name()) || onlyExportedType(pass, object))
		x := strings.TrimPrefix(fn.Name.Name, constructorPrefix)
		if namesType(x, exported) || eponymous || namesImplemented(pass, x, result) || providers[pass.TypesInfo.Defs[fn.Name]] {
			continue
		}
		if suggestion := constructorSuggestion(pass.Pkg.Scope(), x, exported); suggestion != "" {
			pass.Reportf(fn.Name.Pos(), "%s returns %s; name it %s, with any qualifier around or between its words",
				fn.Name.Name, typeName, suggestion)
		}
	}
}

func constructorSuggestion(scope *types.Scope, qualifier, typeName string) string {
	canonical := constructorPrefix + typeName
	if repeatsWords(canonical) {
		return ""
	}
	if scope.Lookup(canonical) == nil {
		return canonical
	}
	for _, qualified := range []string{qualifier + typeName, typeName + qualifier} {
		name := constructorPrefix + qualified
		if scope.Lookup(name) == nil && !repeatsWords(name) && namesType(qualified, typeName) {
			return name
		}
	}
	for i, name := 2, canonical+"Variant"; ; i++ {
		if scope.Lookup(name) == nil && !repeatsWords(name) {
			return name
		}
		name = canonical + "Variant" + strconv.Itoa(i)
	}
}

func repeatsWords(name string) bool {
	words := camelWords(name)
	for i := 1; i < len(words); i++ {
		if words[i] == words[i-1] {
			return true
		}
	}
	return false
}

func onlyFXProviders(pass *analysis.Pass) map[types.Object]bool {
	const fxPath = "go.uber.org/fx"
	providerRefs := map[*ast.Ident]bool{}
	for _, file := range pass.Files {
		ast.PreorderStack(file, nil, func(node ast.Node, stack []ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok || !isPackageFunc(calleeFunc(pass, call), fxPath, "Provide") || discardsFXOption(call, stack) {
				return true
			}
			for _, arg := range call.Args {
				if annotation, ok := ast.Unparen(arg).(*ast.CallExpr); ok && len(annotation.Args) > 0 &&
					isPackageFunc(calleeFunc(pass, annotation), fxPath, "Annotate") {
					arg = annotation.Args[0]
				}
				if ident := providerIdent(arg); ident != nil {
					providerRefs[ident] = true
				}
			}
			return true
		})
	}
	providers, otherUses := map[types.Object]bool{}, map[types.Object]bool{}
	for ident, object := range pass.TypesInfo.Uses {
		if fn, ok := object.(*types.Func); ok && fn.Pkg() == pass.Pkg && fn.Signature().Recv() == nil {
			if providerRefs[ident] {
				providers[fn] = true
			} else {
				otherUses[fn] = true
			}
		}
	}
	for object := range otherUses {
		delete(providers, object)
	}
	return providers
}

func discardsFXOption(option ast.Expr, stack []ast.Node) bool {
	for _, node := range slices.Backward(stack) {
		switch parent := node.(type) {
		case *ast.ParenExpr:
			option = parent
			continue
		case *ast.ExprStmt, *ast.GoStmt, *ast.DeferStmt:
			return true
		case *ast.AssignStmt:
			if i := slices.Index(parent.Rhs, option); i >= 0 && i < len(parent.Lhs) {
				ident, ok := ast.Unparen(parent.Lhs[i]).(*ast.Ident)
				return ok && ident.Name == "_"
			}
		case *ast.ValueSpec:
			if i := slices.Index(parent.Values, option); i >= 0 && i < len(parent.Names) {
				return parent.Names[i].Name == "_"
			}
		}
		return false
	}
	return false
}

func providerIdent(expr ast.Expr) *ast.Ident {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return expr
	case *ast.IndexExpr:
		return providerIdent(expr.X)
	case *ast.IndexListExpr:
		return providerIdent(expr.X)
	}
	return nil
}

// firstResult returns the type of a function's first result, or nil when
// it has none.
func firstResult(pass *analysis.Pass, results *ast.FieldList) types.Type {
	if results == nil {
		return nil
	}
	return pass.TypesInfo.TypeOf(results.List[0].Type)
}

// namesType reports whether the name after New, x, names the type called
// name: name's words appear in x in order, each starting and ending at a word
// boundary, so that qualifiers may come before, after or between them, as in
// NewBufferedCache, bufio.NewReaderSize or NewJSONPBIndentEncoder for a
// JSONPBEncoder.
func namesType(x, name string) bool {
	rest := x
	for _, word := range camelWords(name) {
		found := false
		for offset := 0; !found; {
			index := strings.Index(rest[offset:], word)
			if index < 0 {
				return false
			}
			end := offset + index + len(word)
			found = (offset+index == 0 || isUpper(rest[offset+index])) && (end == len(rest) || !isLower(rest[end]))
			if found {
				rest = rest[end:]
			}
			offset += index + 1
		}
	}
	return true
}

// camelWords splits a MixedCaps name into its words, keeping an initialism
// such as JSONPB or IU whole: a word starts at an upper-case letter that
// follows a lower-case letter or digit, or that precedes a lower-case letter
// after another upper-case letter.
func camelWords(name string) []string {
	var split []string
	start := 0
	for i := 1; i < len(name); i++ {
		afterLower := !isUpper(name[i-1]) && isUpper(name[i])
		endsInitialism := isUpper(name[i-1]) && isUpper(name[i]) && i+1 < len(name) && isLower(name[i+1])
		if afterLower || endsInitialism {
			split = append(split, name[start:i])
			start = i
		}
	}
	return append(split, name[start:])
}

func isUpper(b byte) bool { return 'A' <= b && b <= 'Z' }

func isLower(b byte) bool { return 'a' <= b && b <= 'z' }

// onlyExportedType reports whether typeName is the only type its package
// exports, as Ring is the only type package ring exports.
func onlyExportedType(pass *analysis.Pass, typeName *types.TypeName) bool {
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		if other, ok := scope.Lookup(name).(*types.TypeName); ok && other.Exported() && other != typeName {
			return false
		}
	}
	return typeName.Exported()
}

// namesImplemented reports whether x names, as namesType accepts, an
// interface of the package that result implements. A generic interface,
// or a generic result, is implemented when result has each of the
// interface's methods with the same number of parameters and results.
func namesImplemented(pass *analysis.Pass, x string, result types.Type) bool {
	scope := pass.Pkg.Scope()
	return slices.ContainsFunc(scope.Names(), func(name string) bool {
		typeName, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || !namesType(x, name) {
			return false
		}
		named, ok := typeName.Type().(*types.Named)
		return ok && types.IsInterface(named) && implementsNamed(result, named)
	})
}
