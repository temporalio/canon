package idioms

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"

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
		{
			Info: rule.Info{ID: "defer-in-loop", Class: rule.Bug, Family: "idioms", Source: "general Go correctness and hygiene", Summary: "no defer inside a loop body."}.Mirroring(rule.Check(rule.Revive, "defer"), rule.Check("gocritic", "deferInLoop")),
			Details: "Flags a defer statement whose innermost enclosing for or range loop is in the same function. " +
				"A defer inside a function literal that is itself inside a loop is not flagged, and neither is a " +
				"defer that releases what an iteration variable of the loop selects from outside it: the deferred " +
				"call mentions a variable the loop's own clause declares (a range key or value, or a variable " +
				"of the for statement's init), and every other variable it mentions, apart from those declared " +
				"in the defer itself, is declared outside the loop, as in for i := range managers { " +
				"managers[i].Start(); defer managers[i].Stop() }, where each element lives until the function " +
				"returns by design. A defer of something the iteration creates, such as f, _ := os.Open(name); " +
				"defer f.Close(), or of nothing the iteration selects, such as mu.Lock(); defer mu.Unlock(), " +
				"is still flagged.",
			Check: checkDeferInLoop,
		},
		{
			Info:    rule.Info{ID: idEmptySlice, Source: sourceReview, Class: rule.Style, Family: "idioms", Summary: "declare empty slices as var s []T, not s := []T{}"},
			Details: "Flags empty slice composite literals in := statements and var declarations.",
			Check:   checkEmptySlices,
		},
		{
			Info: rule.Info{ID: "float-equality", Class: rule.Bug, Family: "idioms", Source: "general Go correctness and hygiene", Summary: "no floating-point equality comparisons."},
			Details: "Flags == and != with a floating-point or complex operand when an operand is computed by floating-point " +
				"arithmetic in the function, where rounding makes exact equality unreliable: after parentheses and " +
				"conversions, it is a non-constant +, -, * or / expression of floating-point or complex type, or a " +
				"variable declared in the function that the function assigns such an expression or updates with " +
				"+=, -=, *= or /=. Values that are stored, passed, parsed or returned without arithmetic in the " +
				"function, such as a field, a parameter, a call's result or a constant, compare exactly as set, " +
				"so comparing them is a test of identity or change, not of computed closeness, and is not flagged. " +
				"Also not flagged: both operands constant; both sides the same expression (the x != x NaN test); a " +
				"computed variable compared with the constant 0, a test for nothing accumulated or a guard before " +
				"dividing; a comparison of two operands that the same function also orders with <, <=, > or >=, as " +
				"a sort comparator's tie-break does, where a tolerance would break the ordering; and a test of " +
				"whether a stored value changed, which a tolerance would miss: one operand is a variable the " +
				"function sets once from a plain read of a stored value E (an identifier or field selection chain, " +
				"as in old := r.rate), and the other is a computed value the function stores in E, by assigning it " +
				"to E or keying it into a composite literal under E's field name.",
			Check: checkFloatEquality,
		},
		{
			Info:    rule.Info{ID: "format-quote-verb", Source: googleStyle, Class: rule.Style, Family: "idioms", Summary: "use %q for strings that need quoting"},
			Details: formatQuoteVerbDoc,
			Configure: func(analyzer *analysis.Analyzer) {
				analyzer.FactTypes = []analysis.Fact{new(textBuilderFact)}
				analyzer.Run = syntax.Reporting(checkQuoteVerb)
			},
		},
		{
			Info:    rule.Info{ID: idIndentErrorFlow, Source: sourceReview, Class: rule.Style, Family: "idioms", Summary: "handle the error first and return; the normal path continues unindented"},
			Details: indentErrorFlowHow,
			Check:   checkIndentErrorFlow,
		},
		{
			Info:    rule.Info{ID: "init-only-for-setup", Source: effectiveGo, Class: rule.Style, Family: "idioms", Summary: "use init only for initialization that declarations cannot express"}.Mirroring(rule.Whole("gochecknoinits")),
			Details: noInitDoc,
			Check:   checkInit,
		},
		{
			Info: rule.Info{ID: lineOfSightID, Source: sightSource, Class: rule.Style, Family: "idioms", Summary: "line of sight: the happy path stays at the left margin"},
			Details: "Flags two shapes. First, a function returning an error whose last statement returns a " +
				"visible failure right after an if statement without else whose body has statements besides the " +
				"return it ends with, a nil error: the happy path's logic is indented and the failure is at the margin, " +
				"what Ryer means by \"Don't hide happy path logic inside a nest of indented braces\". An if whose body is " +
				"a lone return is not flagged: it hides no logic, and inverting it only swaps two one-line returns, which " +
				"for a chain of lookups each returning on a hit breaks the chain's parallel shape, and for a compound " +
				"condition needs its negation. A visible failure lists " +
				"every result and its error is a variable other than nil, a field or package member, a " +
				"composite literal, or a call of fmt.Errorf, of a package named errors, or of a function " +
				"named New*. A final return that delegates to another call (return f(x), return nil, f(x)) " +
				"is the main path, and the if before it is a guard clause. Nor is an if whose condition uses " +
				"the error variable the final return propagates without testing it for success with err == nil, " +
				"as errors.Is(err, ErrX) and err != nil && ctx.Err() != nil do: it handles one kind of failure early. Second, an if statement " +
				"whose else block ends with a return and is shorter than the if body, whether or not the body " +
				"returns too: Ryer's \"Avoid else returns; consider flipping the if statement\". An if and else of " +
				"equal length are not flagged: neither is the happy path to keep at the margin. An else-if arm is not flagged: its else is the last of a chain of " +
				"alternatives, which a guard clause would not make clearer.",
			Check: checkLineOfSight,
		},
		{
			Info:    rule.Info{ID: "mutable-globals", Source: googleStyle, Class: rule.Risk, Family: "idioms", Summary: "no mutable package-level variables"}.Mirroring(rule.Whole("gochecknoglobals")),
			Details: mutableGlobalsDoc,
			Check:   checkMutableGlobals,
		},
		{Info: rule.Info{
			ID:    complexityID,
			Class: rule.Style, Family: "idioms",
			Source:  source,
			Summary: "every function fits a weighted-line budget in which nested lines cost more",
		}, Build: newComplexity},
		{Info: rule.Info{ID: gotoID, Source: hygieneSource, Class: rule.Style, Family: "idioms", Summary: "no goto"}, Build: gotoStatements},
		{Info: parsedboundsInfo, IncludeEmptyPackages: true, Build: func() *analysis.Analyzer {
			return &analysis.Analyzer{Name: parsedboundsInfo.ID, Doc: syntax.Cite(parsedboundsInfo.Summary, catalog(), parsedboundsInfo.ID), Run: runParsedBounds, Requires: []*analysis.Analyzer{buildssa.Analyzer}}
		}},
		{Info: rule.Info{ID: repeatedStringsID, Source: hygieneSource, Class: rule.Style, Family: "idioms", Summary: "no string literal repeated three or more times in a package"}.Mirroring(rule.Whole("goconst")), Build: repeatedStrings},
		{
			Info:    rule.Info{ID: idEarlyReturn, Source: cheneySource, Class: rule.Style, Family: "idioms", Summary: "return early: guard clauses, not nested ifs"}.Mirroring(rule.Check(rule.Revive, "early-return")),
			Details: earlyReturnDetail,
			Check:   checkEarlyReturn,
		},
		{Info: rule.Info{ID: idSignatureLayout, Class: rule.Style, Family: "idioms", Source: sourceGuide, Summary: "a split signature has every parameter on one line or one parameter per line"}, Build: signatureLayout},
	}
}
