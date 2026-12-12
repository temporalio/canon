package conventions

import (
	"go/ast"
	"go/constant"
	"go/types"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// versionPattern matches a version directory name such as v1.
var versionPattern = regexp.MustCompile(`^v[0-9]+$`)

// timeFieldPattern matches the Go name of a proto field holding a wall-clock
// instant.
var timeFieldPattern = regexp.MustCompile(`(Time|Timestamp|Started|At)$`)

const (
	convertFile = "convert.go"
	getPrefix   = "Get"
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

// accessorSettings lists the types whose fields are read only through
// accessors.
type accessorSettings struct {
	// Types are the types, with their fields and accessors.
	Types []accessorType `json:"types" example:"[{\"type\":\"example.com/api.Request\",\"fields\":[\"Name\"],\"accessorPrefix\":\"Get\"}]"`
}

// accessorType is a type some of whose fields must be read through
// accessors.
type accessorType struct {
	// Type is the type, written "import/path.Name".
	Type string `json:"type"`
	// Fields are the raw fields that must be read through accessors.
	Fields []string `json:"fields"`
	// AccessorPrefix starts the names of the methods allowed to read them.
	AccessorPrefix string `json:"accessorPrefix"`
}

// entry returns the configured type that named is, or nil.
func (s *accessorSettings) entry(named *types.Named) *accessorType {
	if named == nil || named.Obj().Pkg() == nil {
		return nil
	}
	for index, configured := range s.Types {
		if configured.Type == qualified(named.Obj().Pkg().Path(), named.Obj().Name()) {
			return &s.Types[index]
		}
	}
	return nil
}

func protoRules() []goRule {
	return []goRule{
		coreAPINoProtoRule(),
		protoImportEdgeRule(),
		convertLocationRule(),
		timeUnixNanosRule(),
		fieldAccessorsRule(),
	}
}

// coreAPIDoc says exactly what core-api-no-proto flags.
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
func coreAPINoProtoRule() goRule {
	apiEdge := defaultEdge()
	return goRule{
		info:    rule.Info{ID: "core-api-no-proto", Source: conventionSource, Class: rule.Design, Family: "proto", Summary: "core interfaces and exported functions take and return POGOs, not protos"},
		doc:     coreAPIDoc(),
		options: apiEdge,
		check:   func(pass *analysis.Pass) { checkCoreAPI(pass, apiEdge) },
	}
}

// protoImportEdgeRule describes the rule that proto packages are imported only by v1 packages, gRPC servers and clients, and convert.go.
func protoImportEdgeRule() goRule {
	importEdge := defaultEdge()
	return goRule{
		info: rule.Info{ID: "proto-import-edge", Source: conventionSource, Class: rule.Design, Family: "proto", Summary: "proto packages are imported only by v1 packages, gRPC servers and clients, and convert.go"},
		doc: "Outside edge packages and test-support packages (as for core-api-no-proto), flags an import, in " +
			"a non-test file other than convert.go, of a package that declares a proto message type (one " +
			"declaring ProtoReflect itself, not a hand-written struct embedding a message), unless the file " +
			"measures, encodes or decodes (as for core-api-no-proto) a value whose type holds a message " +
			"of that package: such code works on the wire format. Settings: edge, as for core-api-no-proto.",
		options: importEdge,
		check:   func(pass *analysis.Pass) { checkProtoImport(pass, importEdge) },
	}
}

// convertLocationRule describes the rule that proto-to-POGO conversion functions live in <component>/v1/convert.go.
func convertLocationRule() goRule {
	return goRule{
		info: rule.Info{ID: "proto-convert-location", Source: conventionSource, Class: rule.Style, Family: "proto", Summary: "proto-to-POGO conversion functions live in <component>/v1/convert.go"},
		doc: "Flags a function converting between a proto message and a data type of this package, in " +
			"either direction, that is not in convert.go of a package whose last path element is v<N>, when " +
			"the message is the component's own: its package is <component>/v<N> and the data type's package, " +
			"with any trailing v<N> removed, is named <component> (such as types and api/types/v1). A " +
			"conversion to or from another component's messages has no <component>/v1 to move to. A " +
			"data type is a non-proto struct holding no sync or sync/atomic value, context.Context or " +
			"channel, directly or in a struct it holds by value: a component guarding state with a mutex is " +
			"built or reported on, not converted. The value converted is the first parameter after a " +
			"context.Context, or the receiver of a method without parameters; a function whose first " +
			"parameter is something else, such as a log tag's key or a handler's context, converts nothing. " +
			"A conversion from a proto reads the message (a field or method of it) and returns a data type " +
			"first, holding data of the message (its first result mentions the message or a variable assigned " +
			"from it); one that stores the message whole, or applies it to its receiver and returns a count, " +
			"converts nothing, nor does one wrapping it (see proto-conversion-error). A conversion to a " +
			"proto returns the " +
			"message first, builds it with a composite literal and reads a field of the data type that is " +
			"not itself a message; an RPC call returning a response, or an accessor building a message from " +
			"a message the receiver holds, converts nothing. Protobuf's well-known types (packages under " +
			"google.golang.org/protobuf/types/known) have Go equivalents, not POGOs, and are not converted " +
			"messages; a function returning (T, bool) is a lookup. A struct embedding a message is not one.",
		check: checkConvertLocation,
	}
}

// timeUnixNanosRule describes the rule that proto time fields convert only with time.Unix(0, ns) and t.UnixNano().
func timeUnixNanosRule() goRule {
	return goRule{
		info: rule.Info{ID: "proto-time-unix-nanos", Source: conventionSource, Class: rule.Bug, Family: "proto", Summary: "proto time fields convert only with time.Unix(0, ns) and t.UnixNano()"},
		doc: "A proto time field is an int64 field of a proto message whose name ends in Time, Timestamp, " +
			"Started or At, or its Get method. Flags such a field as time.Unix's seconds, as its nanoseconds " +
			"with non-zero seconds, or as the argument of time.UnixMilli or time.UnixMicro, and flags " +
			"assigning t.Unix(), t.UnixMilli() or t.UnixMicro() to one.",
		check: checkUnixNanos,
	}
}

// fieldAccessorsRule describes the rule that the configured fields of a
// type are read only through its accessors.
func fieldAccessorsRule() goRule {
	accessors := &accessorSettings{}
	return goRule{
		info: rule.Info{ID: "field-accessors-only", Source: conventionSource, Class: rule.Risk, Family: "api", Summary: "fields that have accessors are read through them, not directly"},
		doc: "The types setting lists types, each with its type (written import/path.Name, so a type of the " +
			"same name in another package does not count), fields and accessorPrefix. Flags reading one of a " +
			"type's fields, directly or through its Get method, except inside the type's methods whose names start " +
			"with its accessor prefix, the accessors that compute what readers should see. With no types set, it " +
			"checks nothing.",
		options: accessors,
		check:   func(pass *analysis.Pass) { checkAccessors(pass, accessors) },
	}
}

// containsProto reports whether t is, or is built from, a proto message.
func containsProto(t types.Type) bool {
	return containsMessage(t, isProtoMessage)
}

// containsMessage reports whether t is, or is a slice, array, map or channel
// built from, a type that is matches.
func containsMessage(t types.Type, is func(types.Type) bool) bool {
	switch typed := types.Unalias(t).(type) {
	case *types.Slice:
		return containsMessage(typed.Elem(), is)
	case *types.Array:
		return containsMessage(typed.Elem(), is)
	case *types.Map:
		return containsMessage(typed.Key(), is) || containsMessage(typed.Elem(), is)
	case *types.Chan:
		return containsMessage(typed.Elem(), is)
	}
	return is(t)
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
			if containsProto(t) && !isServiceMessage(t) && !atEdge[position{result: i == 1, index: index}] {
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
	returned := results(c.pass, fn)
	input := convertedInput(c.pass, fn)
	switch {
	case len(returned) == 0 || input == nil:
	case convertsProto(c.pass, fn) && c.isDataType(returned[0]):
		for index := range signature.Params().Len() {
			if signature.Params().At(index) == input {
				edge[position{index: index}] = true
			}
		}
	case isDomainMessage(returned[0]) && c.isDataType(input.Type()) && builds(c.pass, fn.Body, returned[0]) &&
		readsValue(c.pass, fn.Body, input, func(selector *ast.SelectorExpr) bool {
			t := c.pass.TypesInfo.TypeOf(selector)
			_, isFunc := t.Underlying().(*types.Signature)
			return isFieldSelection(c.pass, selector) && !containsProto(t) && !isFunc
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
	if named == nil || isProtoMessage(named) {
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
		receiver := syntax.NamedOf(receiverType(c.pass, fn))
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
	if !isProtoMessage(t) || named.Obj().Pkg() == nil {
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
			callee := calleeFunc(pass, call)
			if callee == nil || callee.Pkg() == nil || !strings.HasPrefix(callee.Pkg().Path(), sdkPrefix) ||
				!slices.Contains(registerMethods(), callee.Name()) {
				return true
			}
			if fn := calleeFunc(pass, &ast.CallExpr{Fun: call.Args[0]}); fn != nil {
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
	receiver := syntax.NamedOf(receiverType(pass, fn))
	return receiver != nil && h.types[receiver.Obj()]
}

func isExportedAPI(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if !fn.Name.IsExported() {
		return false
	}
	receiver := syntax.NamedOf(receiverType(pass, fn))
	return receiver == nil || receiver.Obj().Exported()
}

func checkCoreAPI(pass *analysis.Pass, edge *edgeSettings) {
	if edge.isEdge(pass) || isTestSupport(pass) {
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
		return ok && isProtoMessage(typeName.Type())
	})
}

func checkProtoImport(pass *analysis.Pass, edge *edgeSettings) {
	if edge.isEdge(pass) || isTestSupport(pass) {
		return
	}
	wire := newWireFacts(pass)
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if filepath.Base(fileName(pass, file)) == convertFile {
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

// isConversion reports whether fn converts between a proto message and a
// data type of this package, in either direction. The value converted is
// the one convertedInput returns, and the function must read it: one that
// stores a message whole, or makes an RPC with it, converts nothing. A
// function returning (T, bool) looks up whether there is a T; it converts
// nothing either. A
// conversion to a proto must also build the message with a composite
// literal, copying a field of the data type that is not itself a message
// into it; an accessor building a message from a message the receiver holds
// restructures protos rather than converting a data type.
func isConversion(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	returned := results(pass, fn)
	if len(returned) == 0 || isLookup(returned) {
		return false
	}
	if isPlainData(pass, returned[0]) {
		return convertsProto(pass, fn) && sameComponent(returned[0], convertedInput(pass, fn).Type())
	}
	input := convertedInput(pass, fn)
	return input != nil && isDomainMessage(returned[0]) && isPlainData(pass, input.Type()) &&
		sameComponent(input.Type(), returned[0]) && builds(pass, fn.Body, returned[0]) &&
		readsValue(pass, fn.Body, input, func(selector *ast.SelectorExpr) bool {
			return isFieldSelection(pass, selector) && !containsProto(pass.TypesInfo.TypeOf(selector))
		})
}

// sameComponent reports whether the proto message is one of the component's
// own: its package is <component>/v<N>, for the component whose data type
// data is, the package declaring it with any /v<N> removed, as types and
// api/types/v1 are. That is the pairing the
// codebase organization decision places in <component>/v1/convert.go,
// "conversion functions to/from the core types". A conversion between a
// data type and another component's messages, such as a history type built
// from a persistence record, has no <component>/v1 to move to.
func sameComponent(data, message types.Type) bool {
	messagePath := syntax.NamedOf(message).Obj().Pkg().Path()
	if !versionPattern.MatchString(path.Base(messagePath)) {
		return false
	}
	return path.Base(path.Dir(messagePath)) == componentOf(syntax.NamedOf(data).Obj().Pkg().Path())
}

// componentOf returns the name of the component a package belongs to: its
// last path element, or the one before a trailing v<N>.
func componentOf(packagePath string) string {
	if versionPattern.MatchString(path.Base(packagePath)) {
		packagePath = path.Dir(packagePath)
	}
	return path.Base(packagePath)
}

// convertedInput returns the value a function would convert: its first
// parameter after a context.Context, as in FromProto(ctx, p) or
// ToProto(r), or, for a method without parameters, its receiver, as in
// r.ToProto(). A function whose first parameter is something else, such as
// a log tag's key or a handler's context, converts nothing. It returns nil
// when that value is unnamed or absent.
func convertedInput(pass *analysis.Pass, fn *ast.FuncDecl) types.Object {
	var params []*ast.Ident
	for _, field := range fn.Type.Params.List {
		params = append(params, field.Names...)
	}
	if len(fn.Type.Params.List) == 0 {
		if receiverName(fn) == "" {
			return nil
		}
		return pass.TypesInfo.Defs[fn.Recv.List[0].Names[0]]
	}
	// Unnamed parameters are never read: the loop finds none.
	for _, name := range params {
		if object := pass.TypesInfo.Defs[name]; object != nil && !isContext(object.Type()) {
			return object
		}
	}
	return nil
}

// readsValue reports whether body selects, with a selector accept allows, a
// field or method of the variable value.
func readsValue(pass *analysis.Pass, body *ast.BlockStmt, value types.Object, accept func(*ast.SelectorExpr) bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if selector, ok := n.(*ast.SelectorExpr); ok && accept(selector) {
			owner, ok := ast.Unparen(selector.X).(*ast.Ident)
			found = ok && pass.TypesInfo.Uses[owner] == value
		}
		return !found
	})
	return found
}

// isLookup reports whether results end in a bool, as a function reporting
// whether there is a value does.
func isLookup(returned []types.Type) bool {
	const pair = 2
	return len(returned) >= pair && types.Identical(returned[len(returned)-1], types.Typ[types.Bool])
}

// wellKnownPrefix starts the paths of the packages declaring protobuf's
// well-known types.
const wellKnownPrefix = "google.golang.org/protobuf/types/known/"

// isDomainMessage reports whether t is a proto message other than one of
// protobuf's well-known types (Timestamp, Duration, FieldMask, wrappers and
// the like). Those encode values whose Go equivalents the protobuf library
// provides (AsTime, AsDuration); they have no POGO of their own to convert
// to.
func isDomainMessage(t types.Type) bool {
	return isProtoMessage(t) && !strings.HasPrefix(syntax.NamedOf(t).Obj().Pkg().Path(), wellKnownPrefix)
}

// isPlainData reports whether t is a data type of this package, a POGO in
// the decision's sense: a struct that is not a proto message and holds no
// synchronization or lifecycle state (a sync or sync/atomic value, a
// context.Context or a channel), directly or in a struct it holds by value.
// A component guarding mutable state with a mutex is not one: building it
// from a message, or reporting its state as one, is construction or an
// accessor, not a conversion between two representations of the same data.
func isPlainData(pass *analysis.Pass, t types.Type) bool {
	return isPOGO(pass, t) && !holdsSyncState(structOf(t))
}

func holdsSyncState(structType *types.Struct) bool {
	for field := range structType.Fields() {
		t := field.Type()
		if named := syntax.NamedOf(t); named != nil && named.Obj().Pkg() != nil &&
			slices.Contains([]string{syncPackage, "sync/atomic"}, named.Obj().Pkg().Path()) {
			return true
		}
		if _, isChan := t.Underlying().(*types.Chan); isChan || isContext(t) {
			return true
		}
		if held, ok := t.Underlying().(*types.Struct); ok && holdsSyncState(held) {
			return true
		}
	}
	return false
}

// builds reports whether body has a composite literal of type t, or of the
// type t points to.
func builds(pass *analysis.Pass, body *ast.BlockStmt, t types.Type) bool {
	target := syntax.NamedOf(t)
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if literal, ok := n.(*ast.CompositeLit); ok && syntax.NamedOf(pass.TypesInfo.TypeOf(literal)) == target {
			found = true
		}
		return !found
	})
	return found
}

func checkConvertLocation(pass *analysis.Pass) {
	inVersion := versionPattern.MatchString(path.Base(pass.Pkg.Path()))
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if inVersion && filepath.Base(fileName(pass, file)) == convertFile {
			continue
		}
		for _, fn := range syntax.FuncDecls([]*ast.File{file}) {
			if isConversion(pass, fn) {
				pass.Reportf(fn.Name.Pos(), "move conversion %s to <component>/v1/convert.go", fn.Name.Name)
			}
		}
	}
}

// timeFields recognizes proto time fields.
type timeFields struct {
	pass *analysis.Pass
	// name matches the name of a time field.
	name *regexp.Regexp
}

// is reports whether expr is a proto time field or its getter call.
func (f timeFields) is(expr ast.Expr) bool {
	var owner ast.Expr
	var name string
	switch node := ast.Unparen(expr).(type) {
	case *ast.SelectorExpr:
		owner, name = node.X, node.Sel.Name
	case *ast.CallExpr:
		selector, ok := node.Fun.(*ast.SelectorExpr)
		if !ok || !strings.HasPrefix(selector.Sel.Name, getPrefix) {
			return false
		}
		owner, name = selector.X, strings.TrimPrefix(selector.Sel.Name, getPrefix)
	default:
		return false
	}
	return isProtoMessage(f.pass.TypesInfo.TypeOf(owner)) && f.name.MatchString(name) &&
		types.Identical(f.pass.TypesInfo.TypeOf(expr), types.Typ[types.Int64])
}

func (f timeFields) mentioned(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if expr, ok := n.(ast.Expr); ok && f.is(expr) {
			found = true
		}
		return !found
	})
	return found
}

func isTimeFunc(pass *analysis.Pass, call *ast.CallExpr, names ...string) bool {
	callee := calleeFunc(pass, call)
	if callee == nil || callee.Pkg() == nil || callee.Pkg().Path() != "time" {
		return false
	}
	return slices.Contains(names, callee.Name())
}

func checkUnixNanos(pass *analysis.Pass) {
	fields := timeFields{pass: pass, name: timeFieldPattern}
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CallExpr:
				fields.checkCall(node)
			case *ast.AssignStmt:
				for i, lhs := range node.Lhs {
					if i < len(node.Rhs) && fields.is(lhs) {
						reportSecondsAssignment(pass, node.Rhs[i])
					}
				}
			case *ast.CompositeLit:
				fields.checkLiteral(node)
			}
			return true
		})
	}
}

func (f timeFields) checkCall(call *ast.CallExpr) {
	const (
		message = "proto time fields hold nanoseconds since the epoch; use time.Unix(0, ns)"
		// unixArgs is the number of arguments time.Unix takes.
		unixArgs = 2
	)
	switch {
	case isTimeFunc(f.pass, call, "UnixMilli", "UnixMicro") && len(call.Args) == 1 && f.mentioned(call.Args[0]):
		f.pass.Reportf(call.Pos(), message)
	case !isTimeFunc(f.pass, call, "Unix") || len(call.Args) != unixArgs:
		return
	case f.mentioned(call.Args[0]):
		f.pass.Reportf(call.Pos(), message)
	case f.mentioned(call.Args[1]) && !isZeroConstant(f.pass, call.Args[0]):
		f.pass.Reportf(call.Pos(), message)
	}
}

func isZeroConstant(pass *analysis.Pass, expr ast.Expr) bool {
	value := pass.TypesInfo.Types[expr].Value
	return value != nil && constant.Sign(value) == 0
}

func reportSecondsAssignment(pass *analysis.Pass, rhs ast.Expr) {
	call, ok := ast.Unparen(rhs).(*ast.CallExpr)
	if !ok {
		return
	}
	callee := calleeFunc(pass, call)
	if callee != nil && slices.Contains([]string{"time.Time.Unix", "time.Time.UnixMilli", "time.Time.UnixMicro"}, funcPath(callee)) {
		pass.Reportf(call.Pos(), "proto time fields hold nanoseconds; use t.UnixNano()")
	}
}

func (f timeFields) checkLiteral(literal *ast.CompositeLit) {
	if !isProtoMessage(f.pass.TypesInfo.TypeOf(literal)) {
		return
	}
	for _, element := range literal.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := pair.Key.(*ast.Ident)
		if ok && f.name.MatchString(key.Name) && types.Identical(f.pass.TypesInfo.TypeOf(pair.Key), types.Typ[types.Int64]) {
			reportSecondsAssignment(f.pass, pair.Value)
		}
	}
}

func checkAccessors(pass *analysis.Pass, accessors *accessorSettings) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		receiver := accessors.entry(syntax.NamedOf(receiverType(pass, fn)))
		written := writes(fn.Body)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			selector, ok := n.(*ast.SelectorExpr)
			if !ok || written[selector] {
				return true
			}
			owner := accessors.entry(syntax.NamedOf(pass.TypesInfo.TypeOf(selector.X)))
			if owner == nil || owner == receiver && strings.HasPrefix(fn.Name.Name, owner.AccessorPrefix) {
				return true
			}
			field := strings.TrimPrefix(selector.Sel.Name, getPrefix)
			if slices.Contains(owner.Fields, field) {
				pass.Reportf(selector.Pos(), "read %s through the %s* accessors", selector.Sel.Name, owner.AccessorPrefix)
			}
			return true
		})
	}
}
