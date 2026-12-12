package valsorda

import (
	"github.com/temporalio/lintx/internal/mirrors"
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// The rule IDs.
const (
	constantTimeID   = "constant-time-compare"
	homemadeCryptoID = "no-homemade-crypto"
	seededRandID     = "no-hand-seeded-rng"
)

const (
	source     = "Filippo Valsorda"
	mathRand   = "math/rand"
	mathRandV2 = "math/rand/v2"
)

// catalog describes the package's rules.
func catalog() []rule.Info {
	return []rule.Info{
		{ID: constantTimeID, Class: rule.Bug, Family: "security", Source: source, Summary: "compare secrets in constant time"},
		{ID: homemadeCryptoID, Class: rule.Bug, Family: "security", Source: source, Summary: "no home-made or unapproved cryptography"},
		{ID: seededRandID, Class: rule.Bug, Family: "security", Source: source, Summary: "do not seed random generators by hand for security purposes"},
	}
}

// cryptoSettings configures no-homemade-crypto.
type cryptoSettings struct {
	// Allowed matches import paths of approved third-party cryptography.
	Allowed []rule.Glob `json:"allowed"`
}

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.WithFiles(mirrors.HonourAll(buildAnalyzers(), catalog()))
}

// buildAnalyzers builds the package's analyzers.
func buildAnalyzers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		newConstantTime(),
		newHomemadeCrypto(),
		newSeededRand(),
	}
}

// words splits a name into lower-case words at underscores, digits and other
// non-letters, and case changes.
func words(name string) []string {
	var result []string
	runes := []rune(name)
	start := -1
	flush := func(end int) {
		if start >= 0 {
			result = append(result, strings.ToLower(string(runes[start:end])))
		}
		start = -1
	}
	for i, r := range runes {
		switch {
		case !unicode.IsLetter(r):
			flush(i)
		case start < 0:
			start = i
		case unicode.IsUpper(r) && (unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])):
			flush(i)
			start = i
		}
	}
	flush(len(runes))
	return result
}

// cursorTokens are tokens that a qualifying word makes a pagination cursor,
// a concurrency version or an operation reference: values the holder is
// handed back and that grant nothing, as in NextPageToken, ContinuationToken,
// ConflictToken, OperationToken and BranchToken (which names a history
// branch). Each is two adjacent words joined.
func cursorTokens() []string {
	return []string{"pagetoken", "continuationtoken", "conflicttoken", "operationtoken", "branchtoken"}
}

// cursorToken reports whether split, the words of a name, has a cursor token
// ending at index i.
func cursorToken(split []string, i int) bool {
	return i > 0 && slices.Contains(cursorTokens(), split[i-1]+split[i])
}

// namesCursor reports whether a name names a cursor token.
func namesCursor(name string) bool {
	split := words(name)
	for i := range split {
		if cursorToken(split, i) {
			return true
		}
	}
	return false
}

// sensitive reports whether a name contains one of the words, or two
// adjacent words that join into one of them. A token qualified by a cursor
// word does not count.
func sensitive(name string, vocabulary []string) bool {
	split := words(name)
	for i, word := range split {
		if slices.Contains(vocabulary, word) && !cursorToken(split, i) {
			return true
		}
		if i > 0 && slices.Contains(vocabulary, split[i-1]+word) {
			return true
		}
	}
	return false
}

// secretWords name values that are secrets.
func secretWords() []string {
	return []string{
		"secret", "token", "password", "passwd", "pwd", "apikey", "privatekey", "accesskey",
		"credential", "credentials", "hmac", "mac", "signature", "otp", "csrf",
	}
}

// keyWord names a cryptographic key, but also a lookup or ordering key.
const keyWord = "key"

// unpredictableWords name values that must be unpredictable, other than
// keys.
func unpredictableWords() []string {
	return append(secretWords(), "nonce", "salt", "iv", "session")
}

// keyMaterial reports whether a value of type t can be a cryptographic key:
// a string, a byte slice or array, an interface, or a type declared by a
// cryptography package. A struct, number or other type named a key is a
// lookup or ordering key, such as a map or shard key. So is a name with no
// type, such as the one a type switch binds, which has a type only in each
// of its clauses.
func keyMaterial(t types.Type) bool {
	if t == nil {
		return false
	}
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if named, ok := types.Unalias(t).(*types.Named); ok && named.Obj().Pkg() != nil && cryptoPackage(named.Obj().Pkg().Path()) {
		return true
	}
	switch underlying := t.Underlying().(type) {
	case *types.Basic:
		return underlying.Info()&types.IsString != 0
	case *types.Slice:
		return isByte(underlying.Elem())
	case *types.Array:
		return isByte(underlying.Elem())
	case *types.Interface:
		return true
	}
	return false
}

func isByte(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)
	return ok && basic.Kind() == types.Byte
}

// cryptoPackage reports whether path is standard cryptography or
// golang.org/x/crypto.
func cryptoPackage(path string) bool {
	return strings.HasPrefix(path, "crypto/") || path == xCrypto || strings.HasPrefix(path, xCrypto+"/")
}

// unpredictable reports whether a value named name, of type t, must be
// unpredictable: its name says it is a secret, nonce, salt, IV or session,
// or it is named a key and its type can be key material.
func unpredictable(name string, t types.Type) bool {
	return sensitive(name, unpredictableWords()) || namesKey(name) && keyMaterial(t)
}

// lookupQualifiers are words that, right before key, make it a key that
// selects or orders something, as in FairnessKey, RoutingKey, PartitionKey
// or CacheKey: a label, whatever its type, not key material.
func lookupQualifiers() []string {
	return []string{
		"fairness", "routing", "partition", "shard", "sharding", "cache", "sort", "order", "ordering",
		"lookup", "map", "dedup", "dedupe", "deduplication", "idempotency", "group", "grouping",
		"index", "primary", "foreign", "bucket", "priority", "search", "join", "hash",
	}
}

// namesKey reports whether a name contains the word key, other than right
// after a lookup qualifier.
func namesKey(name string) bool {
	split := words(name)
	for i, word := range split {
		if word == keyWord && (i == 0 || !slices.Contains(lookupQualifiers(), split[i-1])) {
			return true
		}
	}
	return false
}

// randomFunction reports whether a function's name says it produces a value
// that must be unpredictable. A function named a key must return something
// that can be key material.
func randomFunction(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if sensitive(fn.Name.Name, unpredictableWords()) {
		return true
	}
	results := fn.Type.Results
	return namesKey(fn.Name.Name) && results != nil && slices.ContainsFunc(results.List, func(result *ast.Field) bool {
		return keyMaterial(pass.TypesInfo.TypeOf(result.Type))
	})
}

// securityContexts calls visit with each node whose values must be
// unpredictable, and a name for it: the body of a function whose name says
// it produces such a value, and the value assigned to such a name by an
// assignment, declaration or keyed composite literal.
func securityContexts(pass *analysis.Pass, visit func(node ast.Node, context string)) {
	inspect(pass, func(node ast.Node) {
		if fn, ok := node.(*ast.FuncDecl); ok && fn.Body != nil && randomFunction(pass, fn) {
			visit(fn.Body, fn.Name.Name)
		}
		assignments(node, func(target, value ast.Expr) {
			if name := nameOf(target); unpredictable(name, pass.TypesInfo.TypeOf(target)) {
				visit(value, name)
			}
		})
	})
}

// nameOf returns the name an expression refers to: an identifier, a selected
// field or method, or the function a call calls. It returns "" otherwise.
func nameOf(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	case *ast.CallExpr:
		return nameOf(expr.Fun)
	}
	return ""
}

// callee returns the function or method a call statically calls, or nil.
func callee(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}

// calleeIn returns the name of the function a call statically calls when it
// belongs to one of the packages, or "".
func calleeIn(pass *analysis.Pass, call *ast.CallExpr, paths ...string) string {
	fn := callee(pass, call)
	if fn == nil || fn.Pkg() == nil || !slices.Contains(paths, fn.Pkg().Path()) {
		return ""
	}
	return fn.Name()
}

func importPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "`\"")
}

// inspect calls visit for every node of the package's non-generated files.
func inspect(pass *analysis.Pass, visit func(ast.Node)) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			visit(node)
			return true
		})
	}
}

// assignments calls visit for each target name and value in assignments,
// variable and constant declarations, and keyed composite literal elements.
func assignments(node ast.Node, visit func(target, value ast.Expr)) {
	switch node := node.(type) {
	case *ast.AssignStmt:
		for i, value := range node.Rhs {
			if len(node.Lhs) == len(node.Rhs) {
				visit(node.Lhs[i], value)
			}
		}
	case *ast.ValueSpec:
		for i, value := range node.Values {
			if len(node.Names) == len(node.Values) {
				visit(node.Names[i], value)
			}
		}
	case *ast.KeyValueExpr:
		visit(node.Key, node.Value)
	}
}
