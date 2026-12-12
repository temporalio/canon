package security

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// variableTimeComparisons lists, by package, the functions that compare in
// variable time.
func variableTimeComparisons() map[string][]string {
	return map[string][]string{
		"bytes":   {"Equal", "Compare", "EqualFold"},
		"strings": {"Compare", "EqualFold"},
		"reflect": {"DeepEqual"},
		"slices":  {"Equal"},
	}
}

// emptyString reports whether expr is the empty string constant.
func emptyString(pass *analysis.Pass, expr ast.Expr) bool {
	value := pass.TypesInfo.Types[expr].Value
	return value != nil && value.Kind() == constant.String && constant.StringVal(value) == ""
}

func isString(pass *analysis.Pass, expr ast.Expr) bool {
	basic, ok := pass.TypesInfo.TypeOf(expr).Underlying().(*types.Basic)
	return ok && basic.Info()&types.IsString != 0
}

// operandName returns the name an operand refers to, looking through
// parentheses and type conversions such as string(token).
func operandName(pass *analysis.Pass, expr ast.Expr) string {
	expr = ast.Unparen(expr)
	if call, ok := expr.(*ast.CallExpr); ok && len(call.Args) == 1 && pass.TypesInfo.Types[call.Fun].IsType() {
		return operandName(pass, call.Args[0])
	}
	return nameOf(expr)
}

// initializers maps each variable declared with := or var and a value to
// the expression it was initialized with.
func initializers(pass *analysis.Pass) map[types.Object]ast.Expr {
	values := map[types.Object]ast.Expr{}
	record := func(names, initial []ast.Expr) {
		if len(names) != len(initial) {
			return
		}
		for i, name := range names {
			if ident, ok := name.(*ast.Ident); ok && pass.TypesInfo.Defs[ident] != nil {
				values[pass.TypesInfo.Defs[ident]] = initial[i]
			}
		}
	}
	inspect(pass, func(node ast.Node) {
		switch node := node.(type) {
		case *ast.AssignStmt:
			record(node.Lhs, node.Rhs)
		case *ast.ValueSpec:
			names := make([]ast.Expr, len(node.Names))
			for i, name := range node.Names {
				names[i] = name
			}
			record(names, node.Values)
		}
	})
	return values
}

// representationWords name a form a secret takes, as in tokenBytes or
// secretHex, rather than another thing a secret word qualifies, as in
// CredentialProvider or TokenType.
func representationWords() []string {
	return []string{"bytes", "byte", "str", "string", "value", "val", "data", "raw", "hex", "base64", "b64", "hash", "digest"}
}

// namesSecret reports whether a name's head names a secret: a secret word,
// or two adjacent words joining into one, not qualified by a cursor word,
// followed by nothing but representation words. In CredentialProvider or
// SecretName the secret word qualifies the head, which names something else.
func namesSecret(name string) bool {
	split := words(name)
	for i, word := range split {
		secret := slices.Contains(secretWords(), word) && !cursorToken(split, i) ||
			i > 0 && slices.Contains(secretWords(), split[i-1]+word)
		rest := split[i+1:]
		if secret && !slices.ContainsFunc(rest, func(word string) bool { return !slices.Contains(representationWords(), word) }) {
			return true
		}
	}
	return false
}

// comparer finds the secrets among the operands of comparisons.
type comparer struct {
	pass   *analysis.Pass
	values map[types.Object]ast.Expr
}

// isCursor reports whether an operand names a cursor token, or is a
// variable initialized with one, as in current := s.generateConflictToken().
func (c comparer) isCursor(expr ast.Expr) bool {
	if namesCursor(operandName(c.pass, expr)) {
		return true
	}
	ident, ok := ast.Unparen(expr).(*ast.Ident)
	initial, found := c.values[c.pass.TypesInfo.Uses[ident]]
	return ok && found && namesCursor(operandName(c.pass, initial))
}

// secretOperand returns the sensitive name among exprs, or "". It returns ""
// when any operand is a cursor: what is compared with a page or conflict
// token is a cursor too. A constant names no secret: it is a label the
// program is compiled with, not a secret it holds.
func (c comparer) secretOperand(exprs ...ast.Expr) string {
	secret := ""
	for _, expr := range exprs {
		if c.isCursor(expr) {
			return ""
		}
		name := operandName(c.pass, expr)
		if secret == "" && c.pass.TypesInfo.Types[expr].Value == nil && namesSecret(name) {
			secret = name
		}
	}
	return secret
}

func newConstantTime() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(constantTimeID),
		Doc: syntax.Cite("compare secrets in constant time\n\n"+
			"In non-generated files that are not tests, flags == and != between strings when either "+
			"operand names a secret and neither is the empty string, and calls of bytes.Equal, "+
			"bytes.Compare, bytes.EqualFold, strings.Compare, strings.EqualFold, reflect.DeepEqual and "+
			"slices.Equal with an argument that names a secret. Test files are not checked: a timing "+
			"attack needs an attacker timing a check the deployed program makes, and test code is not "+
			"deployed. An operand names a secret when it is an identifier, field or call, possibly "+
			"parenthesized or converted, whose name's head is one of: secret, token, password, passwd, "+
			"pwd, apikey, privatekey, accesskey, credential(s), hmac, mac, signature, otp, csrf; the "+
			"head is the word followed only by words naming a representation (bytes, byte, str, "+
			"string, value, val, data, raw, hex, base64, b64, hash, digest), so tokenBytes names a "+
			"secret while CredentialProvider and TokenType name something a secret word qualifies. "+
			"A constant names no secret. A token "+
			"right after page, continuation, conflict, operation or branch (NextPageToken, "+
			"ConflictToken, BranchToken) is a cursor or reference the holder is handed back, not a "+
			"secret, and a comparison with such an operand, or with a variable initialized with "+
			"one, is not flagged, since the other side is one too.", catalog(), constantTimeID),
		Run: runConstantTime,
	}
}

func runConstantTime(pass *analysis.Pass) (any, error) {
	comparisons := variableTimeComparisons()
	c := comparer{pass: pass, values: initializers(pass)}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.BinaryExpr:
				c.checkSecretEquality(node)
			case *ast.CallExpr:
				c.checkSecretComparison(comparisons, node)
			}
			return true
		})
	}
	return nil, nil
}

// checkSecretEquality reports == and != between strings when an operand
// names a secret and neither is the empty string.
func (c comparer) checkSecretEquality(node *ast.BinaryExpr) {
	pass := c.pass
	if node.Op != token.EQL && node.Op != token.NEQ || !isString(pass, node.X) ||
		emptyString(pass, node.X) || emptyString(pass, node.Y) {
		return
	}
	if name := c.secretOperand(node.X, node.Y); name != "" {
		pass.Reportf(node.Pos(), "%s compares secret %s in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal", node.Op, name)
	}
}

// checkSecretComparison reports a call of a variable-time comparison
// function with an argument that names a secret.
func (c comparer) checkSecretComparison(comparisons map[string][]string, call *ast.CallExpr) {
	pass := c.pass
	fn := syntax.CalleeFunc(pass, call)
	if fn == nil || fn.Pkg() == nil || !slices.Contains(comparisons[fn.Pkg().Path()], fn.Name()) {
		return
	}
	if name := c.secretOperand(call.Args...); name != "" {
		pass.Reportf(call.Pos(), "%s.%s compares secret %s in variable time; use crypto/subtle.ConstantTimeCompare or hmac.Equal", fn.Pkg().Name(), fn.Name(), name)
	}
}
