package security

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
	"github.com/temporalio/lintx/internal/syntax"
)

const xCrypto = "golang.org/x/crypto"

// cryptoWords mark an import path as cryptography.
func cryptoWords() []string {
	return []string{
		"crypto", "cipher", "aes", "chacha", "chacha20", "ecdsa", "ed25519", "rsa", "bcrypt",
		"scrypt", "argon2", "nacl", "jose", "jwt", "jwe", "jws", "pgp", "openpgp", "sodium",
		"hkdf", "pbkdf2", "blake2b", "sha3", "x509",
	}
}

// homemadeWords mark a function name as implementing a cipher.
func homemadeWords() []string {
	return []string{"encrypt", "decrypt", "cipher", "encipher", "decipher"}
}

func isStandard(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

// approvedCrypto reports whether a package path is standard cryptography,
// golang.org/x/crypto, or approved by the settings.
func (s cryptoSettings) approvedCrypto(path string) bool {
	return cryptoPackage(path) || rule.MatchAny(s.Allowed, path)
}

// thirdPartyCrypto reports whether an import path is unapproved, non-standard
// cryptography.
func (s cryptoSettings) thirdPartyCrypto(path string) bool {
	if isStandard(path) || s.approvedCrypto(path) {
		return false
	}
	segments := strings.FieldsFunc(path, func(r rune) bool { return strings.ContainsRune("/.-_", r) })
	return slices.ContainsFunc(segments, func(segment string) bool { return slices.Contains(cryptoWords(), segment) })
}

// callsCrypto reports whether body calls a function of an approved
// cryptography package.
func (s cryptoSettings) callsCrypto(pass *analysis.Pass, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(node ast.Node) bool {
		if call, ok := node.(*ast.CallExpr); ok {
			fn, isFunc := pass.TypesInfo.Uses[calledName(call)].(*types.Func)
			found = found || isFunc && fn.Pkg() != nil && s.approvedCrypto(fn.Pkg().Path())
		}
		return !found
	})
	return found
}

// calledName returns the identifier naming what a call calls, or nil.
func calledName(call *ast.CallExpr) *ast.Ident {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return fun
	case *ast.SelectorExpr:
		return fun.Sel
	}
	return nil
}

func newHomemadeCrypto() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: rule.AnalyzerName(homemadeCryptoID),
		Doc: syntax.Cite("no home-made or unapproved cryptography\n\n"+
			"In non-generated files, flags imports of non-standard packages outside "+
			"golang.org/x/crypto whose path has a segment such as crypto, cipher, aes, chacha20, "+
			"ecdsa, ed25519, rsa, bcrypt, scrypt, argon2, nacl, jose, jwt, pgp, sodium, hkdf, "+
			"pbkdf2, blake2b, sha3 or x509, unless the path matches a glob in the \"allowed\" "+
			"setting (default filippo.io/**). Also flags functions whose name contains encrypt, "+
			"decrypt, cipher, encipher or decipher and whose body calls nothing from crypto/*, "+
			"golang.org/x/crypto or an allowed package.", catalog(), homemadeCryptoID),
	}
	approved := setting.PlainFlags(analyzer, cryptoSettings{Allowed: []rule.Glob{"filippo.io/**"}}, nil)
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		settings, err := approved.Get()
		if err != nil {
			return nil, err
		}
		inspect(pass, func(node ast.Node) {
			switch node := node.(type) {
			case *ast.ImportSpec:
				if path := importPath(node); settings.thirdPartyCrypto(path) {
					pass.Reportf(node.Pos(), "%s is unapproved third-party cryptography; use crypto/*, golang.org/x/crypto or an approved library", path)
				}
			case *ast.FuncDecl:
				if node.Body != nil && sensitive(node.Name.Name, homemadeWords()) && !settings.callsCrypto(pass, node.Body) {
					pass.Reportf(node.Name.Pos(), "%s looks like home-made cryptography: it calls nothing from crypto/* or golang.org/x/crypto", node.Name.Name)
				}
			}
		})
		return nil, nil
	}
	return analyzer
}
