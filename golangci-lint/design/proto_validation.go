package design

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/protosyntax"
	"github.com/temporalio/canon/internal/rule"
	"github.com/temporalio/canon/internal/syntax"
)

// protoConversionErrorRule describes the rule that converting from proto to POGO returns an error.
func protoConversionErrorRule() syntax.ConfiguredRule {
	return syntax.ConfiguredRule{
		Info: rule.Info{ID: "proto-conversion-error", Family: "proto", Source: protosyntax.ConventionSource, Class: rule.Design, Summary: "converting from proto to POGO returns an error"},
		Details: "Flags a function or method converting a proto message, whose first result is a non-proto " +
			"struct of this package and whose last result is not error. The message converted is the first " +
			"parameter after a context.Context, or the receiver of a method without parameters, and the " +
			"function must read it (a field or method of it) and return its data: its first result mentions " +
			"the message or a variable assigned, declared or ranged over from it (or assigned a field from " +
			"it). A method that applies a message to its receiver and returns a report it counts up, such " +
			"as merge statistics, converts nothing. Nor does one wrapping the message: the composite " +
			"literals it returns hold the message itself, or hold its data only as messages (a task " +
			"carrying its persisted info, a calculator keeping a message's rules), since a POGO holds a " +
			"message's data as Go values; literals nested in literals count by their own elements. " +
			"A function that only stores or passes the " +
			"message whole converts nothing, nor does one taking the message after another argument, such " +
			"as a log tag's key or the state it summarizes. Protobuf's well-known types (packages under " +
			"google.golang.org/protobuf/types/known) are values with Go equivalents, not messages with a " +
			"POGO, and a function returning (T, bool) is a lookup, not a conversion. A proto message " +
			"declares ProtoReflect itself: a component embedding one is not a message.",
		Check: checkConversionError,
	}
}

func checkConversionError(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Production(pass.Fset, pass.Files)) {
		returned := syntax.Results(pass, fn)
		if len(returned) == 0 || protosyntax.IsLookup(returned) || !protosyntax.IsPOGO(pass, returned[0]) || !protosyntax.ConvertsProto(pass, fn) {
			continue
		}
		if !syntax.IsErrorType(returned[len(returned)-1]) {
			pass.Reportf(fn.Name.Pos(), "%s converts a proto message; it must return an error too", fn.Name.Name)
		}
	}
}
