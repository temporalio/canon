package program

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/temporalio/lintx/internal/syntax"
)

// The functions main may call besides run and local function values.
func mainCallees() []syntax.Qualified {
	return []syntax.Qualified{
		{Package: osPath, Name: "Exit"},
		{Package: signalPath, Name: "NotifyContext"},
		{Package: contextPath, Name: "Background"},
		{Package: fmtPath, Name: "Fprint"},
		{Package: fmtPath, Name: "Fprintf"},
		{Package: fmtPath, Name: "Fprintln"},
		{Package: logPath, Name: "Fatal"},
		{Package: logPath, Name: "Fatalf"},
		{Package: logPath, Name: "Fatalln"},
	}
}

// exits are the functions that end the program with a status: os.Exit,
// and log.Fatal, log.Fatalf and log.Fatalln, which print and exit with
// status 1.
func exits() []syntax.Qualified {
	return []syntax.Qualified{
		{Package: osPath, Name: "Exit"},
		{Package: logPath, Name: "Fatal"},
		{Package: logPath, Name: "Fatalf"},
		{Package: logPath, Name: "Fatalln"},
	}
}

// isConversion reports whether the call expression is a type conversion
// such as int(code), which calls nothing.
func isConversion(pass *analysis.Pass, call *ast.CallExpr) bool {
	return pass.TypesInfo.Types[call.Fun].IsType()
}

func checkMainCallsRun(pass *analysis.Pass, runName string) {
	if pass.Pkg.Name() != entryPointName {
		return
	}
	mainDecl, ok := syntax.FindFunc(pass, entryPointName)
	if !ok {
		return
	}
	runDecl, ok := syntax.FindFunc(pass, runName)
	if !ok {
		if delegatesProgram(pass, mainDecl) {
			return
		}
		pass.Reportf(mainDecl.Name.Pos(),
			"main should only call %s(ctx, args, getenv, stdin, stdout, stderr); define %s", runName, runName)
		return
	}
	checkRunSignature(pass, runDecl)
	checkMainBody(pass, mainDecl, pass.TypesInfo.Defs[runDecl.Name])
}

// delegatesProgram reports whether func main hands the whole program to
// another package: it has no function literals and no loop, switch, select,
// go or defer statement, and of its calls, those main may make anyway
// aside, exactly one is a package-level function and the rest are methods,
// all declared outside the standard library and the main package, and
// they pass nothing but os.Args or an index or slice of it. That function
// (with the methods of what it returns) is then the program's run: test
// code can already call it to execute the program, and a run in package
// main would only forward to it.
//
// This is deliberately not syntax.ProgramFacts' judgement, which asks
// whether a package is main in all but name and so needs one call to be the
// whole of main's work outside the standard library. Here the question is
// whether main still holds logic a run would move into tested code: methods
// on what the function returns are part of the delegated program, any
// other standard library call or control flow is logic main keeps.
func delegatesProgram(pass *analysis.Pass, mainDecl *ast.FuncDecl) bool {
	functions, logic := 0, false
	ast.Inspect(mainDecl.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit, *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt,
			*ast.SelectStmt, *ast.GoStmt, *ast.DeferStmt:
			logic = true
		case *ast.CallExpr:
			if isConversion(pass, node) {
				return true
			}
			callee := typeutil.Callee(pass.TypesInfo, node)
			if callee != nil && allowedInMain(callee, nil) {
				return true
			}
			fn, ok := callee.(*types.Func)
			if !ok || fn.Pkg() == nil || fn.Pkg() == pass.Pkg || syntax.StandardLibrary(fn.Pkg().Path()) ||
				slices.ContainsFunc(node.Args, func(arg ast.Expr) bool { return !syntax.CommandLine(pass.TypesInfo, arg) }) {
				logic = true
				return true
			}
			if fn.Signature().Recv() == nil {
				functions++
			}
		}
		return true
	})
	return !logic && functions == 1
}

func checkRunSignature(pass *analysis.Pass, runDecl *ast.FuncDecl) {
	params := syntax.FieldTypes(pass, runDecl.Type.Params)
	results := syntax.FieldTypes(pass, runDecl.Type.Results)
	contextFirst := len(params) > 0 && syntax.ContextType().Named(params[0])
	if contextFirst && len(results) == 1 && isStatus(results[0]) {
		return
	}
	pass.Reportf(runDecl.Name.Pos(),
		"%s should take a context.Context first and return an error or an int exit status", runDecl.Name.Name)
}

// isStatus reports whether t is error or int.
func isStatus(t types.Type) bool {
	return types.Identical(t, syntax.ErrorType()) || types.Identical(t, types.Typ[types.Int])
}

func checkMainBody(pass *analysis.Pass, mainDecl *ast.FuncDecl, run types.Object) {
	calledRun, exited := false, false
	ast.Inspect(mainDecl.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || isConversion(pass, call) {
			return true
		}
		callee := typeutil.Callee(pass.TypesInfo, call)
		calledRun = calledRun || callee == run
		exited = exited || slices.ContainsFunc(exits(), func(exit syntax.Qualified) bool { return exit.PackageLevel(callee) })
		if !allowedInMain(callee, run) {
			pass.Reportf(call.Pos(), "main should only set up the context, call %s and exit; move %s into %s",
				run.Name(), types.ExprString(call.Fun), run.Name())
		}
		return true
	})
	if !calledRun {
		pass.Reportf(mainDecl.Name.Pos(), "main never calls %s", run.Name())
	}
	if !exited {
		pass.Reportf(mainDecl.Name.Pos(), "main should call os.Exit or log.Fatal so that a failure gives a non-zero status")
	}
}

func allowedInMain(callee, run types.Object) bool {
	if callee == run {
		return true
	}
	if _, local := callee.(*types.Var); local {
		return true
	}
	for _, allowed := range mainCallees() {
		if allowed.PackageLevel(callee) {
			return true
		}
	}
	return false
}

// servers are the net and net/http functions and methods that listen or
// serve until stopped.
func servers() []syntax.Qualified {
	return []syntax.Qualified{
		{Package: "net", Name: "Listen"},
		{Package: "net", Name: "ListenPacket"},
		{Package: netHTTP, Name: "ListenAndServe"},
		{Package: netHTTP, Name: "ListenAndServeTLS"},
		{Package: netHTTP, Name: "Serve"},
		{Package: netHTTP, Name: "ServeTLS"},
	}
}

// hasWorkToCancel reports whether the program has work that termination
// should cancel: a value of type context.Context, or a call that listens or
// serves. A program with neither, such as a code generator that runs to
// completion, has nothing for signal.NotifyContext to cancel, and the
// default handling of SIGINT already ends it.
func hasWorkToCancel(pass *analysis.Pass) bool {
	found := false
	for _, file := range syntax.Production(pass.Fset, pass.Files) {
		if found {
			break
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if expr, ok := n.(ast.Expr); ok {
				found = syntax.ContextType().Named(pass.TypesInfo.TypeOf(expr))
			}
			if call, ok := n.(*ast.CallExpr); ok && !found {
				callee := typeutil.Callee(pass.TypesInfo, call)
				found = slices.ContainsFunc(servers(), func(server syntax.Qualified) bool { return server.Is(callee) })
			}
			return !found
		})
	}
	return found
}
