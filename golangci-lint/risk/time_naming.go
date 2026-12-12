package risk

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

// durationTypeDoc explains what time-duration-type flags.
const durationTypeDoc = durationTypeFlagged + " " + durationTypeAccepted

// durationTypeFlagged says what time-duration-type flags.
const durationTypeFlagged = "Flags a variable, parameter, result or field of integer or floating-point type that holds a " +
	"span of time. Its name says it may: the last word is a time unit (secs, seconds, ms, millis, minutes, hours, " +
	"nanos, ns, micros, us and similar) or a duration word (timeout, delay, interval, duration, period, ttl, backoff, " +
	"latency, elapsed). The code's use of it decides. It holds a span when the package converts it to a " +
	"time.Duration (time.Duration(timeout) * time.Second), assigns it a value computed from one (d.Seconds()), " +
	"or compares it (==, <, testify's Equal and Less and the like), assigns it, or passes it, possibly converted, " +
	"to a parameter of the package's own function, together with a span; adding a span to something that is not " +
	"an instant, or subtracting one from it, makes it a span, and the difference of two instants is a span. Such " +
	"a span is flagged. A name that is a unit following a word that names its role, such as timeoutSecs, is " +
	"flagged without that evidence, unless it is given a product of a span and a number that is neither a span " +
	"nor a constant, such as a size, or such a number divided by a span, and never a span: byte-seconds and " +
	"bytes per second are not spans, though a span divided by a count, such as an average, is. A duration word " +
	"or a unit alone, such as latency or second, says nothing until the code treats the value as a span: a " +
	"latency counted in simulation steps, or a second that comes after a first, is not time. So is a name ending " +
	"in hour or minute, such as openingHour, which may be a time of day, while RetentionHour, converted with " +
	"time.Duration(RetentionHour) * time.Hour, is flagged, and so is one ending in ns or us, such as numNs, " +
	"which may count namespaces, while timeoutNs, converted with time.Duration(timeoutNs), is flagged."

// durationTypeAccepted says what time-duration-type does not flag.
const durationTypeAccepted = "Not flagged: a count of days, such as lookbackDays, since time.Duration has no day unit on purpose and " +
	"a number of calendar days is what time.Time.AddDate takes; " +
	"names containing a word for an instant (now, unix, epoch, timestamp), such as nowNanos; values that hold an " +
	"instant: passed, possibly converted, to time.Unix, time.UnixMilli, time.UnixMicro or as a calendar " +
	"component to time.Date, given the result of time.Time's Unix methods, or compared, assigned or passed " +
	"together with an instant, or an instant moved by a number; local variables assigned a value computed " +
	"from a time.Duration, by its methods such as Seconds or a conversion, which hold the span in the units an " +
	"outside interface takes (package-level variables are not such boundaries); local variables given a plain " +
	"number by another package, as its function's declared result or by filling the variable through its " +
	"address, that the package converts to a time.Duration (seconds, err := strconv.Atoi(s) before " +
	"time.Duration(seconds) * time.Second); names whose unit follows \"per\", such as countPerSecond, " +
	"which hold rates; and fields whose type a wire format fixes: a field with a json, yaml, toml, xml, protobuf, mapstructure, bson or " +
	"msgpack struct tag (other than \"-\"), and a field of a struct type, or of a struct type nested in its " +
	"fields, whose value or address the package passes to a function or method of an encoding package " +
	"(encoding/json, encoding/xml, encoding/gob, the YAML packages, sigs.k8s.io/yaml or a TOML package), " +
	"as a config file's PollIntervalSecs is: changing its type changes the format others write. Where the " +
	"guide does not say whether such a field may stay a number, the reading that avoids false reports is taken."

// timeUnits are words naming a unit of time.
func timeUnits() []string {
	return []string{
		"sec",
		"secs",
		"second",
		"seconds",
		"ms",
		"msec",
		"msecs",
		"millis",
		"milliseconds",
		"mins",
		"minutes",
		"hrs",
		"hours",
		"nanos",
		"nanoseconds",
		"ns",
		"nsec",
		"nsecs",
		"micros",
		"microseconds",
		"us",
		"usec",
		"usecs",
		"hour",
		"minute",
		"days",
	}
}

// isAmbiguousUnit reports whether a time unit also names something else, so
// that a name ending in it is a span only when the code treats the value as
// one: an openingHour or a startMinute is a time of day, numNs a count of
// namespaces, and validationTimeNs, with a nanosecond count of an instant,
// is not a span either.
func isAmbiguousUnit(unit string) bool {
	switch unit {
	case "hour", "minute", "ns", "us":
		return true
	}
	return false
}

// isCalendarUnit reports whether a time unit is one that time.Duration
// deliberately lacks. The time package defines no unit of a day or larger "to
// avoid confusion across daylight savings time zone transitions", so a count
// of days is calendar arithmetic, for AddDate, rather than a Duration.
func isCalendarUnit(unit string) bool {
	return unit == "days"
}

// durationWords are words naming a span of time.
func durationWords() []string {
	return []string{"timeout", "delay", "interval", "duration", "period", "ttl", "backoff", "latency", "elapsed"}
}

// definedVars calls visit for each variable, parameter, result and field
// declared in a non-generated file.
func definedVars(pass *analysis.Pass, visit func(ident *ast.Ident, v *types.Var)) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			ident, _ := node.(*ast.Ident)
			if ident == nil {
				return true
			}
			if v, ok := pass.TypesInfo.Defs[ident].(*types.Var); ok {
				visit(ident, v)
			}
			return true
		})
	}
}

func isDuration(t types.Type) bool {
	named, _ := t.(*types.Named)
	return named != nil && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == timeTimePath && named.Obj().Name() == "Duration"
}

// isInstantWord reports whether a word of a name says it holds a point in
// time rather than a span.
func isInstantWord(word string) bool {
	switch word {
	case "now", "unix", "epoch", "timestamp":
		return true
	}
	return false
}

// unixInstants returns the variables that the package passes, possibly
// converted, to time.Unix, time.UnixMilli or time.UnixMicro: they hold
// points in time counted from the Unix epoch, not durations. The flow is
// followed back through the parameters of the package's own functions that
// are instants, such as seconds in func at(seconds int) time.Time {
// return time.Unix(int64(seconds), 0) }, and through assignments to
// instants, such as i := start before at(i).
func unixInstants(pass *analysis.Pass) map[types.Object]bool {
	instants := map[types.Object]bool{}
	mark := func(expr ast.Expr) {
		if object := syntax.IdentObject(pass, convertedOperand(pass, expr)); object != nil {
			instants[object] = true
		}
	}
	for size := -1; size != len(instants); {
		size = len(instants)
		syntax.EachCall(pass, func(call *ast.CallExpr) {
			fn := syntax.CalleeFunc(pass, call)
			if syntax.IsPackageFunc(fn, timeTimePath, "Unix") || syntax.IsPackageFunc(fn, timeTimePath, "UnixMilli") || syntax.IsPackageFunc(fn, timeTimePath, "UnixMicro") {
				for _, arg := range call.Args {
					mark(arg)
				}
				return
			}
			if fn == nil || fn.Pkg() != pass.Pkg {
				return
			}
			params := fn.Origin().Signature().Params()
			for i, arg := range call.Args[:min(len(call.Args), params.Len())] {
				if instants[params.At(i)] {
					mark(arg)
				}
			}
		})
		eachAssignment(pass, func(target, value ast.Expr) {
			if instants[syntax.IdentObject(pass, target)] {
				mark(value)
			}
		})
	}
	return instants
}

// eachAssignment calls visit for each target and value of the plain
// assignments and variable declarations with values, in the non-generated
// files, that assign one value to each target. An operator assignment,
// such as x += y, does not give x the value y.
func eachAssignment(pass *analysis.Pass, visit func(target, value ast.Expr)) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				if (node.Tok == token.ASSIGN || node.Tok == token.DEFINE) && len(node.Lhs) == len(node.Rhs) {
					for i, target := range node.Lhs {
						visit(target, node.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				if len(node.Names) == len(node.Values) {
					for i, name := range node.Names {
						visit(name, node.Values[i])
					}
				}
			}
			return true
		})
	}
}

// convertedToDuration returns the variables and fields that the package
// converts to a time.Duration, as in time.Duration(timeout) * time.Second:
// numbers it treats as time.
func convertedToDuration(pass *analysis.Pass) map[types.Object]bool {
	converted := map[types.Object]bool{}
	syntax.EachCall(pass, func(call *ast.CallExpr) {
		if len(call.Args) != 1 || !pass.TypesInfo.Types[call.Fun].IsType() || !isDuration(pass.TypesInfo.TypeOf(call.Fun)) {
			return
		}
		ast.Inspect(call.Args[0], func(node ast.Node) bool {
			if ident, ok := node.(*ast.Ident); ok {
				converted[pass.TypesInfo.Uses[ident]] = true
			}
			return true
		})
	})
	return converted
}

// convertsDuration reports whether the expression calls a method of
// time.Duration, such as Seconds, or converts a time.Duration to another
// type.
func convertsDuration(pass *analysis.Pass, expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		call, _ := node.(*ast.CallExpr)
		if call == nil {
			return !found
		}
		if fn := syntax.CalleeFunc(pass, call); fn != nil {
			recv := fn.Signature().Recv()
			found = found || recv != nil && isDuration(recv.Type())
		} else if len(call.Args) == 1 && pass.TypesInfo.Types[call.Fun].IsType() {
			found = found || isDuration(pass.TypesInfo.TypeOf(call.Args[0]))
		}
		return !found
	})
	return found
}

// convertedOperand returns the operand of a type conversion, such as x in
// int64(x), looking through any number of them, and expr itself otherwise.
func convertedOperand(pass *analysis.Pass, expr ast.Expr) ast.Expr {
	expr = ast.Unparen(expr)
	call, _ := expr.(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || !pass.TypesInfo.Types[call.Fun].IsType() {
		return expr
	}
	return convertedOperand(pass, call.Args[0])
}

// timePath is the import path of package time.
const timeTimePath = "time"

func checkDurationType(pass *analysis.Pass) {
	usage := newTimeUsage(pass)
	wire := wireFields(pass)
	definedVars(pass, func(ident *ast.Ident, variable *types.Var) {
		basic, _ := variable.Type().(*types.Basic)
		if basic == nil || basic.Info()&types.IsNumeric == 0 || usage.instants[variable] || usage.boundary(variable) || wire[variable] {
			return
		}
		all := words(ident.Name)
		if len(all) == 0 || slices.ContainsFunc(all, isInstantWord) {
			return
		}
		last, previous := all[len(all)-1], all[:len(all)-1]
		if len(previous) > 0 && previous[len(previous)-1] == "per" {
			return
		}
		if usage.spans[variable] && (slices.Contains(timeUnits(), last) && !isCalendarUnit(last) || slices.Contains(durationWords(), last)) ||
			slices.Contains(timeUnits(), last) && !isCalendarUnit(last) && !isAmbiguousUnit(last) && namesRole(previous) && !usage.compound(variable) {
			pass.Reportf(ident.Pos(), "make %s a time.Duration", ident.Name)
		}
	})
}

// namesRole reports whether the words before a unit name the role of the
// value, as timeout does in timeoutSecs, rather than nothing or a count, as
// in two days.
func namesRole(previous []string) bool {
	return slices.ContainsFunc(previous, func(word string) bool { return !slices.Contains(countWords(), word) })
}

// countWords are words naming a number of units.
func countWords() []string {
	return strings.Fields("zero one two three four five six seven eight nine ten eleven twelve fifteen " +
		"twenty thirty forty fifty sixty ninety hundred thousand half quarter few several")
}
