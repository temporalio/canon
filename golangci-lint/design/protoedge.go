package design

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/protosyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
)

// edgeSettings says which packages are at the network edge.
type edgeSettings struct {
	// Edge lists globs over package paths, relative to the module, that may
	// use proto types freely.
	Edge []rule.Glob `json:"edge"`
}

func defaultEdge() *edgeSettings {
	return &edgeSettings{Edge: []rule.Glob{
		"**/v[0-9]*", "**/v[0-9]*/**", "**/server", "**/server/**", "**/client", "**/client/**",
	}}
}

func (e *edgeSettings) isEdge(pass *analysis.Pass) bool {
	packagePath := rule.ImportPath(pass.Pkg.Path()).Within(syntax.ModulePath(pass))
	return rule.MatchAny(e.Edge, packagePath)
}

// coreAPIDoc says exactly what proto-core-api flags.
func coreAPIDoc() string {
	return "Outside edge packages and test-support packages (those whose non-test files import testing, " +
		"gomock or testify), flags exported functions, methods of exported types and methods of " +
		"exported interfaces whose parameters or results contain a proto message type (one declaring " +
		"ProtoReflect itself, not a struct embedding one). A request or response message of a gRPC " +
		"service, one that a method of a <Service>Server interface of its package takes or returns, does " +
		"not count: code taking or building it implements the service, the gRPC server at the network " +
		"edge. Nor do the functions and methods the package registers with a Temporal SDK worker " +
		"(RegisterWorkflow, RegisterActivity and their WithOptions forms, given a function, a method " +
		"value, or a value whose exported methods are all activities): their parameters and results are " +
		"payloads the Temporal service carries and records in history, the network edge as a gRPC " +
		"service's messages are. A parameter or result in wire form does not count either: a value " +
		"measured, encoded or decoded (the argument of Size, Marshal, MarshalAppend or Unmarshal of " +
		"google.golang.org/protobuf/proto, protojson or github.com/golang/protobuf/proto, or the " +
		"receiver or argument of a message's own method of those names), directly, through an element " +
		"(ranged over, indexed) or a variable it is assigned to unchanged, or through a parameter of a " +
		"function of the package in wire form; a variable holding what Marshal returns; and a result " +
		"returning such a variable, a literal holding one, or a function's result in wire form. A field " +
		"or getter read from a value holds that value's encoded bytes only when it holds no message: " +
		"measuring a message read from a parameter puts only that message in wire form, not the " +
		"parameter. Nor does the converted side of a conversion count: the message a function converts " +
		"(as convert-location reads it) into a data type, or the message it builds and returns, " +
		"copying a field of a data type that is neither a message nor a function into it; a data type " +
		"is a named struct that is not a message, or an interface of this package (a number, string, " +
		"error or context computed from a message is not one). A method of an exported interface " +
		"counts these exemptions from the package's methods of that name on types implementing it. " +
		"Settings: edge, globs over module-relative package paths."
}

// coreAPINoProtoRule describes the rule that core interfaces and exported functions take and return POGOs, not protos.
func coreAPINoProtoRule() syntax.ConfiguredRule {
	apiEdge := defaultEdge()
	return syntax.ConfiguredRule{
		Info:    rule.Info{ID: "proto-core-api", Family: "proto", Source: protosyntax.ConventionSource, Class: rule.Design, Summary: "core interfaces and exported functions take and return POGOs, not protos"},
		Details: coreAPIDoc(),
		Options: apiEdge,
		Check:   func(pass *analysis.Pass) { checkCoreAPI(pass, apiEdge) },
	}
}

// protoImportEdgeRule describes the rule that proto packages are imported only by v1 packages, gRPC servers and clients, and convert.go.
func protoImportEdgeRule() syntax.ConfiguredRule {
	importEdge := defaultEdge()
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "proto-import-edge", Family: "proto", Source: protosyntax.ConventionSource, Class: rule.Design, Summary: "proto packages are imported only by v1 packages, gRPC servers and clients, and convert.go"},
		Details: "Outside edge packages and test-support packages (as for proto-core-api), flags an import, in " +
			"a non-test file other than convert.go, of a package that declares a proto message type (one " +
			"declaring ProtoReflect itself, not a hand-written struct embedding a message), unless the file " +
			"measures, encodes or decodes (as for proto-core-api) a value whose type holds a message " +
			"of that package: such code works on the wire format. Settings: edge, as for proto-core-api.",
		Options: importEdge,
		Check:   func(pass *analysis.Pass) { checkProtoImport(pass, importEdge) },
	}
}

// position is a parameter or result of a signature.
type position struct {
	result bool
	index  int
}

// exposesProto reports whether the signature has a parameter or result
// containing a proto message, other than as the request and response
// messages of a gRPC service (code that takes or builds those implements the
// service, the gRPC server at the network edge) or at a position atEdge
// holds.
func exposesProto(signature *types.Signature, atEdge map[position]bool) bool {
	for i, tuple := range []*types.Tuple{signature.Params(), signature.Results()} {
		for index := range tuple.Len() {
			t := tuple.At(index).Type()
			if protosyntax.ContainsProto(t) && !isServiceMessage(t) && !atEdge[position{result: i == 1, index: index}] {
				return true
			}
		}
	}
	return false
}

// coreAPI finds the parameters and results of a package's functions that
// are at the network edge although the package is not.
type coreAPI struct {
	pass *analysis.Pass
	wire *wireFacts
	// decls are the package's functions and methods.
	decls []*ast.FuncDecl
}

// atEdge returns the positions of fn's signature at the network edge: those
// in wire form (see wireFacts), the message a conversion from a proto
// converts, and the message a conversion to a proto returns.
func (c coreAPI) atEdge(fn *ast.FuncDecl) map[position]bool {
	edge := map[position]bool{}
	signature := signatureOf(c.pass, fn)
	for i, tuple := range []*types.Tuple{signature.Params(), signature.Results()} {
		for index := range tuple.Len() {
			if c.wire.wire[tuple.At(index)] {
				edge[position{result: i == 1, index: index}] = true
			}
		}
	}
	returned := syntax.Results(c.pass, fn)
	input := protosyntax.ConvertedInput(c.pass, fn)
	switch {
	case len(returned) == 0 || input == nil:
	case protosyntax.ConvertsProto(c.pass, fn) && c.isDataType(returned[0]):
		for index := range signature.Params().Len() {
			if signature.Params().At(index) == input {
				edge[position{index: index}] = true
			}
		}
	case protosyntax.IsDomainMessage(returned[0]) && c.isDataType(input.Type()) && protosyntax.Builds(c.pass, fn.Body, returned[0]) &&
		protosyntax.ReadsValue(c.pass, fn.Body, input, func(selector *ast.SelectorExpr) bool {
			t := c.pass.TypesInfo.TypeOf(selector)
			_, isFunc := t.Underlying().(*types.Signature)
			return syntax.IsFieldSelection(c.pass, selector) && !protosyntax.ContainsProto(t) && !isFunc
		}):
		edge[position{result: true}] = true
	}
	return edge
}

// isDataType reports whether t is the other side of a conversion: a named
// type, not a proto message, that is a struct, or an interface declared in
// this package (such as the Partition a task queue message parses into).
// A number, a string, an error or a context.Context computed from a
// message is not a representation of it.
func (c coreAPI) isDataType(t types.Type) bool {
	named := syntax.NamedOf(t)
	if named == nil || protosyntax.IsProtoMessage(named) {
		return false
	}
	switch named.Underlying().(type) {
	case *types.Struct:
		return true
	case *types.Interface:
		return named.Obj().Pkg() == c.pass.Pkg
	}
	return false
}

// implementedAtEdge returns the positions at the network edge of the
// methods, called name, of the package's types implementing iface.
func (c coreAPI) implementedAtEdge(iface *types.Interface, name string) map[position]bool {
	edge := map[position]bool{}
	for _, fn := range c.decls {
		receiver := syntax.NamedOf(syntax.ReceiverType(c.pass, fn))
		if fn.Name.Name != name || receiver == nil || !types.Implements(types.NewPointer(receiver), iface) {
			continue
		}
		for at := range c.atEdge(fn) {
			edge[at] = true
		}
	}
	return edge
}

// isServiceMessage reports whether t is a proto message that a method of a
// gRPC server interface (<Service>Server) of the message's package takes or
// returns: one of the service's requests or responses.
func isServiceMessage(t types.Type) bool {
	named := syntax.NamedOf(t)
	if !protosyntax.IsProtoMessage(t) || named.Obj().Pkg() == nil {
		return false
	}
	scope := named.Obj().Pkg().Scope()
	for _, name := range scope.Names() {
		iface, ok := scope.Lookup(name).Type().Underlying().(*types.Interface)
		if !ok || !strings.HasSuffix(name, "Server") {
			continue
		}
		for method := range iface.Methods() {
			signature := method.Signature()
			for _, tuple := range []*types.Tuple{signature.Params(), signature.Results()} {
				for v := range tuple.Variables() {
					if types.Identical(v.Type(), t) {
						return true
					}
				}
			}
		}
	}
	return false
}

// sdkPrefix starts the import paths of the Temporal Go SDK's packages.
const sdkPrefix = "go.temporal.io/sdk/"

// registerMethods are the SDK registry methods that make a function, or the
// exported methods of a type, a workflow or activity.
func registerMethods() []string {
	return []string{"RegisterWorkflow", "RegisterWorkflowWithOptions", "RegisterActivity", "RegisterActivityWithOptions"}
}

// handlerSet holds the workflows and activities a package registers with a
// Temporal worker.
type handlerSet struct {
	// funcs are functions and methods registered one by one.
	funcs map[*types.Func]bool
	// types are types registered whole: all their exported methods are
	// activities.
	types map[*types.TypeName]bool
}

// temporalHandlers returns the workflows and activities the package
// registers with a Temporal SDK registry. Their parameters and results are
// payloads the Temporal service carries over the network and records in
// history: like a gRPC service's requests and responses, they are the
// network edge.
func temporalHandlers(pass *analysis.Pass) handlerSet {
	handlers := handlerSet{funcs: map[*types.Func]bool{}, types: map[*types.TypeName]bool{}}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			callee := syntax.CallObject(pass, call)
			if callee == nil || callee.Pkg() == nil || !strings.HasPrefix(callee.Pkg().Path(), sdkPrefix) ||
				!slices.Contains(registerMethods(), callee.Name()) {
				return true
			}
			if fn := syntax.CallObject(pass, &ast.CallExpr{Fun: call.Args[0]}); fn != nil {
				handlers.funcs[fn] = true
			} else if named := syntax.NamedOf(pass.TypesInfo.TypeOf(call.Args[0])); named != nil {
				handlers.types[named.Obj()] = true
			}
			return true
		})
	}
	return handlers
}

// handles reports whether fn is a registered workflow or activity.
func (h handlerSet) handles(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if object, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func); ok && h.funcs[object] {
		return true
	}
	receiver := syntax.NamedOf(syntax.ReceiverType(pass, fn))
	return receiver != nil && h.types[receiver.Obj()]
}

func isExportedAPI(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if !fn.Name.IsExported() {
		return false
	}
	receiver := syntax.NamedOf(syntax.ReceiverType(pass, fn))
	return receiver == nil || receiver.Obj().Exported()
}

func checkCoreAPI(pass *analysis.Pass, edge *edgeSettings) {
	if edge.isEdge(pass) || syntax.IsTestSupport(pass) {
		return
	}
	handlers := temporalHandlers(pass)
	api := coreAPI{
		pass:  pass,
		wire:  newWireFacts(pass),
		decls: syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)),
	}
	for _, fn := range api.decls {
		if isExportedAPI(pass, fn) && !handlers.handles(pass, fn) && exposesProto(signatureOf(pass, fn), api.atEdge(fn)) {
			pass.Reportf(fn.Name.Pos(), "%s exposes a proto type outside the network edge; use a POGO", fn.Name.Name)
		}
	}
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.TypeSpec)
			if !ok || !spec.Name.IsExported() {
				return true
			}
			if iface, ok := spec.Type.(*ast.InterfaceType); ok {
				api.reportInterfaceProto(spec, iface)
			}
			return true
		})
	}
}

func (c coreAPI) reportInterfaceProto(spec *ast.TypeSpec, iface *ast.InterfaceType) {
	declared, _ := c.pass.TypesInfo.Defs[spec.Name].Type().Underlying().(*types.Interface)
	for _, method := range iface.Methods.List {
		if _, ok := method.Type.(*ast.FuncType); !ok || len(method.Names) == 0 {
			continue
		}
		signature, _ := c.pass.TypesInfo.Defs[method.Names[0]].Type().(*types.Signature)
		if exposesProto(signature, c.implementedAtEdge(declared, method.Names[0].Name)) {
			c.pass.Reportf(method.Names[0].Pos(), "%s.%s exposes a proto type outside the network edge; use a POGO",
				spec.Name.Name, method.Names[0].Name)
		}
	}
}

func declaresProto(pkg *types.Package) bool {
	scope := pkg.Scope()
	return slices.ContainsFunc(scope.Names(), func(name string) bool {
		typeName, ok := scope.Lookup(name).(*types.TypeName)
		return ok && protosyntax.IsProtoMessage(typeName.Type())
	})
}

func checkProtoImport(pass *analysis.Pass, edge *edgeSettings) {
	if edge.isEdge(pass) || syntax.IsTestSupport(pass) {
		return
	}
	wire := newWireFacts(pass)
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if filepath.Base(syntax.FileName(pass, file)) == protosyntax.ConvertFile {
			continue
		}
		for _, spec := range file.Imports {
			if imported := pass.TypesInfo.PkgNameOf(spec); imported != nil && declaresProto(imported.Imported()) &&
				!wire.declaresWire(file, imported.Imported()) {
				pass.Reportf(spec.Pos(), "only edge packages and convert.go import proto package %s", imported.Imported().Path())
			}
		}
	}
}
