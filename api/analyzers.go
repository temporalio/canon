package api

import (
	"fmt"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/setting"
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
		{Info: rule.Info{ID: semanticsID, Class: rule.Design, Family: "api", Source: kennedySource, Summary: "each type uses value semantics or pointer semantics, never both"}, Build: newSemantics},
		syntax.Configured(constructorCallsValidateRule),
		{
			Info:    rule.Info{ID: "constructor-name", Source: effectiveGo, Class: rule.Style, Family: "api", Summary: "a constructor of type T is named NewT, or New for the package's own type"},
			Details: constructorNameDoc,
			Check:   checkConstructorName,
		},
		syntax.Configured(constructorRejectsMalformedRule),
		syntax.Configured(constructorRequiredRule),
		syntax.Configured(criticalPrivateFieldsRule),
		{
			Info:    rule.Info{ID: idDistinctParams, Source: cheneySource, Class: rule.Design, Family: "api", Summary: "APIs must be hard to misuse: no two adjacent parameters of the same type"},
			Details: distinctParamsDetail,
			Check:   checkDistinctParams,
		},
		syntax.Configured(fieldAccessorsRule),
		{
			Info: rule.Info{ID: idInterfaceForMock, Source: sourceReview, Class: rule.Design, Family: "api", Summary: "don't define an interface just so you can mock it"},
			Details: "Flags an interface, declared in a non-test file, implemented by exactly one type declared in non-test files " +
				"and by at least one type declared in _test.go files, when the package's non-test files, generated ones included, " +
				"never call its methods through an interface value. An interface the package itself consumes is on the consumer side of " +
				"the API, where Code Review Comments puts interfaces and their test fakes; implementations in other " +
				"packages may exist that the analyzer cannot see.",
			Check: checkInterfaceForMock,
		},
		{
			Info: rule.Info{ID: idNamedResults, Source: sourceReview, Class: rule.Style, Family: "api", Summary: "named results only where they document something"},
			Details: "Flags named results of a function with a body unless two results have identical types, the body has " +
				"a defer statement, or a name documents a result whose meaning its type does not give: a result of a " +
				"basic type (bool, int, string and the like, not a named type) or of a function type, with a name of " +
				"more than one letter that the function's name does not contain, as in ExecuteTask() (taskDropped bool, " +
				"err error). Code Review Comments allows names when \"the meaning of a result isn't clear from context\"; " +
				"a one-letter name, or one the function's name already says, as in IsValid() (valid bool), documents nothing.",
			Check: checkNamedResults,
		},
		{
			Info:    rule.Info{ID: idNarrowParams, Source: cheneySource, Class: rule.Design, Family: "api", Summary: "functions require only the behaviour they use: accept the narrowest interface"},
			Details: narrowParamsDetail,
			Check:   checkNarrowParams,
		},
		{
			Info:    rule.Info{ID: idNoNilArgs, Source: cheneySource, Class: rule.Design, Family: "api", Summary: "don't take nil as a meaningful argument"},
			Details: noNilArgsDetail,
			Check:   checkNilArgs,
		},
		{
			Info: rule.Info{ID: idSmallPointer, Source: sourceReview, Class: rule.Style, Family: "api", Summary: "don't pass pointers to small values to save bytes"},
			Details: "Flags a parameter that points to a boolean, numeric or string type or to an interface, the fixed-size " +
				"values Code Review Comments names (*string, *io.Reader), when the function uses it and only reads through " +
				"it: it never writes through it, compares it with nil, calls a method on it, or passes it on. Pointers to " +
				"structs are not flagged, however small, since the advice does not apply to \"small structs that might " +
				"grow\". Nor is a parameter to which a defer statement in the package passes an address, as in " +
				"`defer recordResult(&err)`: the pointer lets the deferred call see the value the variable holds when " +
				"the function returns, not save bytes. Functions whose signature is fixed elsewhere are not checked: methods that " +
				"implement an interface declaring a method of the same name, in the package or any package it imports, " +
				"and functions and methods used as values rather than only called.",
			Check: checkSmallPointers,
		},
		{
			Info:    rule.Info{ID: idReturnConcrete, Source: sourceReview, Class: rule.Design, Family: "api", Summary: "return concrete types, not interfaces"},
			Details: returnConcreteHow,
			Check:   checkReturnConcrete,
		},
		{
			Info: rule.Info{ID: idSmallInterfaces, Source: bourgonSource, Class: rule.Design, Family: "api", Summary: "interfaces are small and owned by the consumer"},
			Details: fmt.Sprintf("Flags interface types with more than maxMethods members (setting maxMethods, default %d), "+
				"counting the methods an interface declares and each interface it embeds as one: composing small interfaces is "+
				"the idiom, and an embedded interface that is too big is reported where it is declared. "+
				"Also flags exported interfaces that a type declared at package level in a hand-written, non-test file of the "+
				"same package implements (a generated mock does not count) but that no function parameter, struct field or "+
				"result of an interface method in the package uses: "+
				"an interface returned by a method of another interface is part of that interface's contract. A variadic parameter uses its element type. "+
				"An interface with an unexported method is not flagged as declared next to its implementation: only its own package can implement it, "+
				"so no consumer could declare it (the option type of the functional options pattern is one).", defaultMaxMethods),
			Configure: func(analyzer *analysis.Analyzer) {
				settings := setting.PlainFlags(analyzer, interfaceSettings{MaxMethods: defaultMaxMethods}, nil)
				analyzer.Run = setting.Run(settings, func(pass *analysis.Pass, interfaces interfaceSettings) {
					checkInterfaces(pass, interfaces.MaxMethods)
				})
			},
		},
		{
			Info:    rule.Info{ID: "unexported-default", Source: googleStyle, Class: rule.Style, Family: "api", Summary: "unexported is the default; export only what other packages use"},
			Details: unexportedDefaultDoc,
			Check:   checkUnexportedDefault,
		},
		{
			Info:    rule.Info{ID: idUnusedInterface, Source: sourceReview, Class: rule.Style, Family: "api", Summary: "don't define an interface before a second implementation or a consumer needs it"},
			Details: "Flags an unexported interface, declared with an interface type literal in a non-test file, that the package never refers to.",
			Check:   checkUnusedInterfaces,
		},
		{
			Info:    rule.Info{ID: idUsefulZeroValue, Source: cheneySource, Class: rule.Design, Family: "api", Summary: "make the zero value useful"},
			Details: zeroValueDetail,
			Check:   checkZeroValue,
		},
		syntax.Configured(validateMethodRule),
		syntax.Configured(validatedConstructorErrorRule),
		{
			Info:    rule.Info{ID: idVariadic, Source: cheneySource, Class: rule.Style, Family: "api", Summary: "prefer variadic ...T over []T parameters when callers usually pass a few items"},
			Details: variadicDetail,
			Check:   checkVariadic,
		},
	}
}
