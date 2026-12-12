package proto

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// protobufEncodingPackages are the packages whose wire operations (see
// wireOperations) measure, encode and decode messages.
func protobufEncodingPackages() []string {
	return []string{
		"google.golang.org/protobuf/proto",
		"google.golang.org/protobuf/encoding/protojson",
		"github.com/golang/protobuf/proto",
	}
}

// wireOperations name the functions and methods that work on a message's
// encoded form: its size once encoded, the encoding and the decoding.
func wireOperations() []string {
	return []string{"Size", "Marshal", "MarshalAppend", "Unmarshal"}
}

// encoders name the wire operations returning the encoding.
func encoders() []string {
	return []string{"Marshal", "MarshalAppend"}
}

// wireFacts records the values the package's functions measure, encode or
// decode in protobuf's encoded form. Such code deals with the wire format,
// which the Protos vs. POGOs decision keeps in protos at the network edge
// ("Ability to optimize proto messages for network efficiency/size").
type wireFacts struct {
	pass *analysis.Pass
	// wire holds the variables in wire form: those measured, encoded or
	// decoded, those holding an encoding, the parameters whose value or
	// elements are, and the results returning one.
	wire map[types.Object]bool
	// inputs holds the expressions measured, encoded or decoded.
	inputs map[ast.Expr]bool
	// holds records the functions declaring a variable in wire form.
	holds map[*ast.FuncDecl]bool
}

// newWireFacts finds the package's values in wire form. A value passed to a
// function of the package whose parameter is in wire form is too, so it
// repeats until nothing changes.
func newWireFacts(pass *analysis.Pass) *wireFacts {
	w := &wireFacts{pass: pass, wire: map[types.Object]bool{}, inputs: map[ast.Expr]bool{}, holds: map[*ast.FuncDecl]bool{}}
	decls := syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files))
	for found := -1; found != len(w.wire); {
		found = len(w.wire)
		for _, fn := range decls {
			w.scan(fn)
		}
	}
	return w
}

// scan marks the values fn puts in wire form, then its parameters and
// results that are.
func (w *wireFacts) scan(fn *ast.FuncDecl) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			for _, input := range w.inputsOf(node) {
				w.inputs[input] = true
				w.mark(fn, wireValue(w.pass, input))
			}
		case *ast.AssignStmt:
			if call, ok := ast.Unparen(node.Rhs[0]).(*ast.CallExpr); ok && w.encodes(call) {
				w.mark(fn, node.Lhs[0])
			}
		}
		return true
	})
	if !w.holds[fn] {
		return
	}
	signature := signatureOf(w.pass, fn)
	for param := range signature.Params().Variables() {
		if w.reaches(fn, param) {
			w.wire[param] = true
		}
	}
	results := signature.Results()
	syntax.Returns(fn, func(stmt *ast.ReturnStmt) {
		for i := range results.Len() {
			var returned bool
			switch len(stmt.Results) {
			case 0:
				// A bare return: a named result is in wire form itself.
			case results.Len():
				returned = w.returnsWire(stmt.Results[i], 0)
			default:
				// One call returning every result.
				returned = w.returnsWire(stmt.Results[0], i)
			}
			if returned {
				w.wire[results.At(i)] = true
			}
		}
	})
}

// mark records the variable expr names, if any, as in wire form.
func (w *wireFacts) mark(fn *ast.FuncDecl, expr ast.Expr) {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return
	}
	if variable, ok := w.pass.TypesInfo.ObjectOf(ident).(*types.Var); ok {
		w.wire[variable] = true
		w.holds[fn] = true
	}
}

// encodes reports whether call is a wire operation returning the encoding.
func (w *wireFacts) encodes(call *ast.CallExpr) bool {
	callee := syntax.CallObject(w.pass, call)
	return callee != nil && slices.Contains(encoders(), callee.Name()) && isWireOperation(callee)
}

// isWireOperation reports whether callee is a wire operation of a
// protobuf encoding package or a message's own.
func isWireOperation(callee *types.Func) bool {
	if !slices.Contains(wireOperations(), callee.Name()) {
		return false
	}
	if recv := callee.Signature().Recv(); recv != nil && isProtoMessage(recv.Type()) {
		return true
	}
	return slices.Contains(protobufEncodingPackages(), callee.Pkg().Path())
}

// inputsOf returns the expressions call measures, encodes or decodes: every
// argument of a wire operation, and the receiver of a message's own, and
// the arguments a function of this package takes as parameters in wire
// form.
func (w *wireFacts) inputsOf(call *ast.CallExpr) []ast.Expr {
	callee := syntax.CallObject(w.pass, call)
	if callee == nil {
		return nil
	}
	callee = callee.Origin()
	signature := callee.Signature()
	if isWireOperation(callee) {
		inputs := slices.Clone(call.Args)
		if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && signature.Recv() != nil &&
			isProtoMessage(signature.Recv().Type()) {
			inputs = append(inputs, selector.X)
		}
		return inputs
	}
	params := signature.Params()
	var inputs []ast.Expr
	for i, arg := range call.Args {
		index := i
		if signature.Variadic() {
			index = min(i, params.Len()-1)
		}
		if index < params.Len() && w.wire[params.At(index)] {
			inputs = append(inputs, arg)
		}
	}
	return inputs
}

// reaches reports whether param's value is in wire form: param itself, or a
// variable it flows to unchanged, assigned or ranged over (an element of
// it), is. A value merely read from it, such as a field holding a message,
// is a value of its own.
func (w *wireFacts) reaches(fn *ast.FuncDecl, param *types.Var) bool {
	aliases := map[types.Object]bool{param: true}
	flow := func(source, target ast.Expr) bool {
		root, ok := sameValue(source).(*ast.Ident)
		if !ok || !aliases[w.pass.TypesInfo.ObjectOf(root)] {
			return false
		}
		ident, ok := sameValue(target).(*ast.Ident)
		object := w.pass.TypesInfo.ObjectOf(ident)
		if !ok || object == nil || aliases[object] {
			return false
		}
		aliases[object] = true
		return true
	}
	for changed := true; changed; {
		changed = false
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.RangeStmt:
				changed = node.Value != nil && flow(node.X, node.Value) || changed
			case *ast.AssignStmt:
				for i := range node.Lhs {
					changed = len(node.Lhs) == len(node.Rhs) && flow(node.Rhs[i], node.Lhs[i]) || changed
				}
			}
			return true
		})
	}
	for alias := range aliases {
		if w.wire[alias] {
			return true
		}
	}
	return false
}

// returnsWire reports whether a returned expression is in wire form: a
// variable in wire form, a composite literal holding one (an encoding in
// the blob carrying it), or result index of a function of this package
// returning one.
func (w *wireFacts) returnsWire(expr ast.Expr, index int) bool {
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok {
		expr = ast.Unparen(unary.X)
	}
	switch node := expr.(type) {
	case *ast.CompositeLit:
		return slices.ContainsFunc(node.Elts, func(element ast.Expr) bool {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				element = pair.Value
			}
			return w.isWireVariable(element)
		})
	case *ast.CallExpr:
		callee := syntax.CallObject(w.pass, node)
		if callee == nil {
			return false
		}
		results := callee.Origin().Signature().Results()
		return w.wire[results.At(index)]
	}
	return w.isWireVariable(expr)
}

// isWireVariable reports whether expr is a variable in wire form, or an
// element of one.
func (w *wireFacts) isWireVariable(expr ast.Expr) bool {
	root, ok := sameValue(expr).(*ast.Ident)
	return ok && w.wire[w.pass.TypesInfo.ObjectOf(root)]
}

// declaresWire reports whether file measures, encodes or decodes a value
// whose type holds a message of pkg.
func (w *wireFacts) declaresWire(file *ast.File, pkg *types.Package) bool {
	for input := range w.inputs {
		if input.Pos() >= file.Pos() && input.Pos() < file.End() &&
			containsMessage(w.pass.TypesInfo.TypeOf(input), func(t types.Type) bool {
				return isProtoMessage(t) && syntax.NamedOf(t).Obj().Pkg() == pkg
			}) {
			return true
		}
	}
	return false
}

// sameValue returns the variable whose value, or an element of it, expr
// is: x for x, x[i], *x or &x, or the expression itself otherwise.
func sameValue(expr ast.Expr) ast.Expr {
	switch node := ast.Unparen(expr).(type) {
	case *ast.IndexExpr:
		return sameValue(node.X)
	case *ast.StarExpr:
		return sameValue(node.X)
	case *ast.UnaryExpr:
		return sameValue(node.X)
	}
	return ast.Unparen(expr)
}

// wireValue returns the variable whose value is measured, encoded or
// decoded when expr is: the variable sameValue finds, or, for a field or
// getter holding no message, such as a blob's encoded bytes, the variable
// holding it. It returns nil for any other expression, such as a message
// read from a field: that message alone is measured.
func wireValue(pass *analysis.Pass, expr ast.Expr) ast.Expr {
	switch node := sameValue(expr).(type) {
	case *ast.Ident:
		return node
	case *ast.SelectorExpr:
		if !containsProto(pass.TypesInfo.TypeOf(node)) {
			return wireValue(pass, node.X)
		}
	case *ast.CallExpr:
		selector, ok := ast.Unparen(node.Fun).(*ast.SelectorExpr)
		if ok && len(node.Args) == 0 && !containsProto(pass.TypesInfo.TypeOf(node)) {
			return wireValue(pass, selector.X)
		}
	}
	return nil
}

// signatureOf returns the signature fn declares.
func signatureOf(pass *analysis.Pass, fn *ast.FuncDecl) *types.Signature {
	signature, _ := pass.TypesInfo.Defs[fn.Name].Type().(*types.Signature)
	return signature
}
