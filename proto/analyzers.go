package proto

import (
	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// Analyzers are the package's analyzers. Each reads its settings from its
// flags when it first runs.
var Analyzers = newAnalyzers()

// newAnalyzers returns a new copy of the package's analyzers.
func newAnalyzers() []*analysis.Analyzer {
	return syntax.BuildAnalyzers(definitions())
}

// catalog describes the package's rules.
func catalog() []rule.Info {
	return syntax.RuleInfos(definitions())
}

func definitions() []syntax.Definition {
	return []syntax.Definition{
		syntax.Configured(coreAPINoProtoRule),
		syntax.Configured(protoConversionErrorRule),
		syntax.Configured(convertLocationRule),
		{
			Info: rule.Info{ID: "proto-copy", Class: rule.Bug, Family: "proto", Source: "general Go correctness and hygiene", Summary: "do not copy protocol buffer messages by value."}.Mirroring(rule.Check("govet", "copylocks")),
			Details: "Flags a parameter, result, variable or struct field whose type is a message struct type T (where *T " +
				"has a ProtoReflect method that is not promoted through an embedded pointer), a dereference *m that " +
				"yields such a value, and a composite literal T{} that is not immediately addressed with &. Not " +
				"flagged, because nothing is copied: a variable declared without a value (var m T), a variable " +
				"declared from or assigned a composite literal (m := T{...}, var m = T{...}, m = T{...}), and a struct type that holds the " +
				"message through an embedded pointer, such as struct{ *pb.Info }, whose copies share the message.",
			Check: checkProtoCopy,
		},
		{
			Info: rule.Info{ID: "proto-equality", Class: rule.Bug, Family: "proto", Source: "general Go correctness and hygiene", Summary: "compare protocol buffer messages with proto.Equal."},
			Details: "Flags == and != between two protocol buffer messages (types with a ProtoReflect method) when neither " +
				"side is nil, and reflect.DeepEqual with a message argument. Not flagged, as identity checks: a " +
				"variable compared with an argument of the call that assigned it, such as y := f(x) then y != x " +
				"(did f return a new message?), where m.GetF() and m.F count as the same argument; a range value " +
				"compared with an element of what it ranges over, a composite literal listing it or a slice the " +
				"function appends it to (which element is this?); and a comparison in the body of an if statement " +
				"whose condition only tests its operands for nil, joined by ||, as in if a == nil || b == nil " +
				"{ return a == b }, where == agrees with proto.Equal; and operands that may hold the same pointer, " +
				"following parameters to the arguments the package passes for them (to functions of the package and " +
				"to function literals bound to variables) and range values to the elements of the composite literal " +
				"ranged over, as in a helper given config, failover and one of the two, which asks original == config " +
				"(which one is this?).",
			Check: checkProtoEquality,
		},
		{
			Info: rule.Info{ID: "proto-getter", Class: rule.Risk, Family: "proto", Source: "general Go correctness and hygiene", Summary: "read protocol buffer fields through their getters."}.Mirroring(rule.Whole("protogetter")),
			Details: "Outside generated files, flags each read of m.Field, where m is a pointer to a message type " +
				"(one declaring ProtoReflect itself, not promoting it from an embedded message) that has a " +
				"GetField method, when m may be nil. ghostiam/protogetter exists \"to aid developers in preventing " +
				"invalid memory address or nil pointer dereference errors\", and the pointers that may be nil are " +
				"the ones read from a field: m is flagged when it is a field selection of pointer type " +
				"(req.Execution.WorkflowId, where unset message fields are nil), a call of a message's getter " +
				"that returns a pointer (req.GetExecution().RunId), or a variable assigned one of these anywhere " +
				"in the package (exec := req.Execution; exec.RunId). A parameter, a call result, a range value or an " +
				"element is not (req.Namespace). Also flagged is the dereference of an optional field (*m.Opt), whose pointer " +
				"is nil when unset, wherever m comes from. Not flagged where flow analysis proves the pointer " +
				"not nil: m (or m.Opt) is a local variable or a field path rooted at one (detail.Info) that " +
				"every path to the read has dereferenced (m.F, *m), found not nil by a condition (if m == nil " +
				"{ return }, m != nil && m.F, for m != nil, a switch case, with !, && and ||), or assigned &T{...} or new(T), and has not been " +
				"assigned since, nor has a path it extends. Only variables that no other function assigns and " +
				"whose address is never taken qualify; a call given a path's base as an argument or receiver " +
				"(other than a getter), or any call of a function value, forgets the path; a function literal " +
				"starts knowing nothing; a path through panic ends; and the order of the reads in one statement " +
				"is unspecified but for && and ||. Also not flagged: " +
				"a write path, that is the field and every selector, index, dereference or parenthesis it is " +
				"the operand of up to an assignment target, ++ or -- operand, & operand or the first argument " +
				"of append (m.A.B[0].C = x); an optional field, one whose " +
				"type is a pointer while GetField returns a non-pointer (proto3 optional and proto2 scalars), " +
				"when its pointer is used for presence: compared with nil, passed as an argument to a function " +
				"or method call (not a conversion or built-in), returned, or assigned, declared or keyed into a " +
				"pointer-typed target; and a chain of field selections passed to a testify assertion that its " +
				"zero value passes (False, Zero, Empty, Nil, or Equal, EqualValues or Exactly against a constant " +
				"zero or nil), where getters would turn a nil message into a silent pass instead of a failing " +
				"test. Each read is reported at the field name.",
			Check: checkProtoGetter,
		},
		syntax.Configured(protoImportEdgeRule),
		syntax.Configured(timeUnixNanosRule),
	}
}
