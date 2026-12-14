package style

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const typeMembersContiguousDoc = `Keep a defined type and its members together in each handwritten
production file. The run starts at the type declaration and ends at its
last member in the file. Unexported package-level functions can also
appear in the run.

Members include methods on the type or its pointer, including generic
and aliased receivers. A function whose name starts with New or Must
is a member when its first result is the type or its pointer. A const
or var declaration is a member when every name in it has the type,
including constants whose type comes from an earlier iota specification.
Each type is checked independently. Move an interrupting declaration
with its attached comments.`

func checkTypeMembersContiguous(pass *analysis.Pass) {
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		checkFileTypeMembers(pass, file)
	}
}

type typeMemberDecl struct {
	memberOf *types.TypeName
	helper   bool
}

func checkFileTypeMembers(pass *analysis.Pass, file *ast.File) {
	members := make([]typeMemberDecl, len(file.Decls))
	lastMember := make(map[*types.TypeName]int)
	for i, decl := range file.Decls {
		member := classifyTypeMember(pass, decl)
		members[i] = member
		if member.memberOf != nil {
			lastMember[member.memberOf] = i
		}
	}

	for i, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			name := pass.TypesInfo.Defs[spec.(*ast.TypeSpec).Name].(*types.TypeName)
			if !name.IsAlias() && lastMember[name] > i {
				reportTypeInterruptions(pass, file.Decls, members, name, i+1, lastMember[name])
			}
		}
	}
}

func reportTypeInterruptions(pass *analysis.Pass, decls []ast.Decl, members []typeMemberDecl, name *types.TypeName, start, end int) {
	for i := start; i < end; i++ {
		if member := members[i]; member.helper || member.memberOf == name {
			continue
		}
		decl := decls[i]
		pass.Reportf(decl.Pos(), "declaration %s interrupts the members of %s; move it before type %s or after its last member",
			topLevelDeclName(decl), name.Name(), name.Name())
	}
}

func classifyTypeMember(pass *analysis.Pass, decl ast.Decl) typeMemberDecl {
	switch decl := decl.(type) {
	case *ast.FuncDecl:
		if decl.Recv != nil {
			return typeMemberDecl{memberOf: namedTypeObject(syntax.NamedOf(syntax.ReceiverType(pass, decl)))}
		}
		return typeMemberDecl{memberOf: constructorType(pass.TypesInfo, decl), helper: !decl.Name.IsExported()}
	case *ast.GenDecl:
		if decl.Tok == token.VAR || decl.Tok == token.CONST {
			return typeMemberDecl{memberOf: valueDeclType(pass.TypesInfo, decl)}
		}
		return typeMemberDecl{}
	default:
		return typeMemberDecl{}
	}
}

func constructorType(info *types.Info, decl *ast.FuncDecl) *types.TypeName {
	if !strings.HasPrefix(decl.Name.Name, "New") && !strings.HasPrefix(decl.Name.Name, "Must") {
		return nil
	}
	results := info.Defs[decl.Name].Type().(*types.Signature).Results()
	if results.Len() == 0 {
		return nil
	}
	return namedTypeObject(syntax.NamedOf(results.At(0).Type()))
}

func valueDeclType(info *types.Info, decl *ast.GenDecl) *types.TypeName {
	var common *types.TypeName
	for _, spec := range decl.Specs {
		for _, id := range spec.(*ast.ValueSpec).Names {
			named, _ := types.Unalias(info.Defs[id].Type()).(*types.Named)
			name := namedTypeObject(named)
			if name == nil || (common != nil && common != name) {
				return nil
			}
			common = name
		}
	}
	return common
}

func namedTypeObject(named *types.Named) *types.TypeName {
	if named == nil {
		return nil
	}
	return named.Origin().Obj()
}

func topLevelDeclName(decl ast.Decl) string {
	switch decl := decl.(type) {
	case *ast.FuncDecl:
		return decl.Name.Name
	case *ast.GenDecl:
		if len(decl.Specs) == 0 {
			return decl.Tok.String()
		}
		switch spec := decl.Specs[0].(type) {
		case *ast.TypeSpec:
			return spec.Name.Name
		case *ast.ValueSpec:
			return spec.Names[0].Name
		default:
			return decl.Tok.String()
		}
	default:
		return ""
	}
}
