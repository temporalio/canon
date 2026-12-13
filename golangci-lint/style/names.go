package style

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/canon/internal/syntax"
)

const blank = "_"

// consistentNamesDetail explains what the consistent parameter names rule flags.
const consistentNamesDetail = "Flags a function parameter whose type is a named non-interface type (or a pointer to " +
	"one) declared in the analyzed package or, in module mode, in the analyzed module, " +
	"when it names the same concept as a more common name for parameters of that type in the package's non-test " +
	"files, but spells it differently: Cheney asks for one name per concept, so only the minority spellings are " +
	"flagged, measured against the majority. " +
	"The parameters of function literals, interface methods, and fields and types of function type count towards the " +
	"majority but are not flagged, and a spelling that only function literals use is not a reference: a literal's " +
	"parameter is short-lived, and Cheney lets its name be short for that. " +
	"Spellings are ranked by how many parameters use them; on a tie, the one that appears first in the package's " +
	"files, in file-name order, ranks higher, as the deterministic choice. Each spelling becomes a reference name " +
	"unless it names the concept of a higher-ranked reference differently, in which case it is flagged against that " +
	"reference. " +
	"A name that qualifies the other with a role, ending in all of its words (currentMutableState or targetCluster " +
	"for mutableState or cluster), names the same concept the same way and is not flagged. " +
	"Nor are two names that qualify the same ending of the type's name with different roles (minVersionedTransition " +
	"and currentVersionedTransition for a VersionedTransition, schedulerRef and invokerRef for a ComponentRef): " +
	"their qualifiers start with different words, neither an abbreviation of the other (its letters, from the same " +
	"first letter, in order). parentExecutionInfo and parentInfo, which share their role, and nsEntry and " +
	"namespaceEntry, which abbreviate it, are flagged. " +
	"A parameter is neither checked nor counted when its function's receiver, another parameter or a result has the " +
	"same type, or a pointer to it: two values of one type in one scope need names for their roles. " +
	"Types from the standard library or other modules, and interface types, are not checked: they stand for many concepts. " +
	"Nor are recursive struct types, with a field holding values of the type itself through pointers, slices, arrays " +
	"or maps, such as a tree node with a Parent *Node: their values play structural roles, so root, parent and node " +
	"name different concepts."

// nameTags are the words that name a kind of type.
type nameTags struct {
	prefixes []string
	suffixes []string
}

func tagsFor(typ types.Type) nameTags {
	switch typ := typ.Underlying().(type) {
	case *types.Map:
		return nameTags{prefixes: []string{"map"}, suffixes: []string{"Map"}}
	case *types.Slice:
		return nameTags{prefixes: []string{"slice", "arr", "list"}, suffixes: []string{"Slice", "List", "Array", "Arr"}}
	case *types.Array:
		return nameTags{prefixes: []string{"arr"}, suffixes: []string{"Array", "Arr"}}
	case *types.Pointer:
		return nameTags{prefixes: []string{"ptr"}, suffixes: []string{"Ptr", "Pointer"}}
	case *types.Chan:
		return nameTags{prefixes: []string{"chan"}, suffixes: []string{"Chan"}}
	case *types.Basic:
		return basicTags(typ)
	}
	return nameTags{}
}

func basicTags(basic *types.Basic) nameTags {
	switch {
	case basic.Info()&types.IsString != 0:
		return nameTags{prefixes: []string{"str"}, suffixes: []string{"Str", "String"}}
	case basic.Info()&types.IsInteger != 0:
		return nameTags{prefixes: []string{"int"}, suffixes: []string{"Int"}}
	case basic.Info()&types.IsBoolean != 0:
		return nameTags{prefixes: []string{"bool"}, suffixes: []string{"Bool"}}
	}
	return nameTags{}
}

// namesType reports whether a name carries one of the tags of its type.
func namingNamesType(name string, tags nameTags) bool {
	for _, prefix := range tags.prefixes {
		if len(name) > len(prefix) && strings.HasPrefix(name, prefix) && unicode.IsUpper(rune(name[len(prefix)])) {
			return true
		}
	}
	for _, suffix := range tags.suffixes {
		if len(name) > len(suffix) && strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func checkTypeInName(pass *analysis.Pass) {
	syntax.Inspect(syntax.Handwritten(pass.Files), func(node ast.Node) {
		ident, ok := node.(*ast.Ident)
		if !ok {
			return
		}
		if variable, ok := pass.TypesInfo.Defs[ident].(*types.Var); ok && namingNamesType(ident.Name, tagsFor(variable.Type())) {
			pass.Reportf(ident.Pos(), "%s names its type; name what it holds instead", ident.Name)
		}
	})
}

// occurrence is a parameter the consistent names rule compares: the
// function it belongs to, whether the rule checks it, as it does those of
// function declarations, and whether it is a function literal's.
type occurrence struct {
	ident    *ast.Ident
	function string
	checked  bool
	literal  bool
}

// spelling is one name parameters of a type are given: how many are, the
// first function that uses it, preferring a function declaration, and
// whether any signature other than a function literal's uses it.
type spelling struct {
	name     string
	count    int
	function string
	declared bool
	signed   bool
}

// parameterNames holds a package's parameters by type, in the order the
// types first appear.
type parameterNames struct {
	keys      []string
	byType    map[string][]occurrence
	typeNames map[string]string
}

// conceptKey returns the type a field names, without one level of pointer,
// as types.TypeString prints it.
func conceptKey(pass *analysis.Pass, field *ast.Field) string {
	return types.TypeString(syntax.Deref(pass.TypesInfo.TypeOf(field.Type)), nil)
}

// signatureCounts counts, by conceptKey, the values a function declares:
// its receiver, parameters and results.
func signatureCounts(pass *analysis.Pass, receiver *ast.FieldList, signature *ast.FuncType) map[string]int {
	counts := map[string]int{}
	for _, list := range []*ast.FieldList{receiver, signature.Params, signature.Results} {
		if list == nil {
			continue
		}
		for _, field := range list.List {
			counts[conceptKey(pass, field)] += max(len(field.Names), 1)
		}
	}
	return counts
}

// funcTypeOf returns the function type a node declares, the receiver of a
// method declaration, a name for the function, and whether its parameters
// are checked: those of function declarations are, while those of function
// literals, interface methods and fields and types of function type only
// count towards the package's names.
func funcTypeOf(node ast.Node) (signature *ast.FuncType, receiver *ast.FieldList, name string, checked bool) {
	switch node := node.(type) {
	case *ast.FuncDecl:
		return node.Type, node.Recv, node.Name.Name, true
	case *ast.FuncLit:
		return node.Type, nil, functionLiteral, false
	case *ast.Field:
		if signature, ok := node.Type.(*ast.FuncType); ok && len(node.Names) == 1 {
			return signature, nil, node.Names[0].Name, false
		}
	case *ast.TypeSpec:
		if signature, ok := node.Type.(*ast.FuncType); ok {
			return signature, nil, node.Name.Name, false
		}
	}
	return nil, nil, "", false
}

// functionLiteral names a function literal in place of a function name.
const functionLiteral = "a function literal"

// collectParameters returns the parameters of the package's non-test
// files that the consistent names rule compares.
func collectParameters(pass *analysis.Pass) *parameterNames {
	names := &parameterNames{byType: map[string][]occurrence{}, typeNames: map[string]string{}}
	syntax.Inspect(syntax.Production(pass.Fset, pass.Files), func(node ast.Node) {
		signature, receiver, function, checked := funcTypeOf(node)
		if signature == nil {
			return
		}
		counts := signatureCounts(pass, receiver, signature)
		for _, field := range signature.Params.List {
			named, ok := syntax.Deref(pass.TypesInfo.TypeOf(field.Type)).(*types.Named)
			if !ok || types.IsInterface(named) || !syntax.DeclaredInModule(pass, named.Obj()) || recursive(named) || counts[types.TypeString(named, nil)] > 1 {
				continue
			}
			for _, ident := range field.Names {
				if ident.Name != blank {
					names.add(named, occurrence{ident: ident, function: function, checked: checked, literal: function == functionLiteral})
				}
			}
		}
	})
	return names
}

// add records a parameter of a named type.
func (n *parameterNames) add(named *types.Named, param occurrence) {
	key := types.TypeString(named, nil)
	if _, found := n.byType[key]; !found {
		n.keys = append(n.keys, key)
		n.typeNames[key] = named.Obj().Name()
	}
	n.byType[key] = append(n.byType[key], param)
}

func checkConsistentNames(pass *analysis.Pass) {
	names := collectParameters(pass)
	for _, key := range names.keys {
		params := names.byType[key]
		references := referenceNames(params, names.typeNames[key])
		for _, param := range params {
			if reference, minority := references[param.ident.Name]; minority && param.checked {
				pass.Reportf(param.ident.Pos(), "parameter of type %s is named %s here but %s in %s, as %d of the package's %d such parameters are; use one name for one concept",
					key, param.ident.Name, reference.name, reference.function, reference.count, len(params))
			}
		}
	}
}

// referenceNames maps each minority spelling of a type's parameters to the
// spelling it should be: the package's most common name for the same
// concept. Spellings are taken from the most to the least common, ties in
// the order they first appear; each becomes a reference unless it names the
// concept of an earlier reference differently, in which case it maps to the
// first such reference. A spelling only function literals use is neither: a
// literal's parameter is short-lived, and its name may be short for that.
func referenceNames(params []occurrence, typeName string) map[string]spelling {
	index := map[string]int{}
	var spellings []spelling
	for _, param := range params {
		at, found := index[param.ident.Name]
		if !found {
			at = len(spellings)
			index[param.ident.Name] = at
			spellings = append(spellings, spelling{name: param.ident.Name})
		}
		if !spellings[at].declared && (spellings[at].function == "" || param.checked) {
			spellings[at].function, spellings[at].declared = param.function, param.checked
		}
		spellings[at].signed = spellings[at].signed || !param.literal
		spellings[at].count++
	}
	slices.SortStableFunc(spellings, func(one, other spelling) int { return other.count - one.count })
	var canonical []spelling
	minority := map[string]spelling{}
	for _, candidate := range spellings {
		if !candidate.signed {
			continue
		}
		at := slices.IndexFunc(canonical, func(reference spelling) bool {
			return !sameConcept(reference.name, candidate.name) && !distinctRoles(reference.name, candidate.name, typeName)
		})
		if at < 0 {
			canonical = append(canonical, candidate)
		} else {
			minority[candidate.name] = canonical[at]
		}
	}
	return minority
}

// recursive reports whether a named struct type has a field that holds
// values of the type itself, directly or through pointers, slices, arrays
// or maps, as a tree node's parent or a list element's next does. Values of
// such a type play structural roles, such as root, parent, child or node,
// that are different concepts named by different names.
func recursive(named *types.Named) bool {
	structure, ok := named.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for field := range structure.Fields() {
		if types.Identical(element(field.Type()), named) {
			return true
		}
	}
	return false
}

// element returns the type a field type holds values of, through pointers,
// slices, arrays and maps.
func element(typ types.Type) types.Type {
	for {
		switch container := typ.(type) {
		case *types.Pointer:
			typ = container.Elem()
		case *types.Slice:
			typ = container.Elem()
		case *types.Array:
			typ = container.Elem()
		case *types.Map:
			typ = container.Elem()
		default:
			return typ
		}
	}
}

// sameConcept reports whether two parameter names name the same concept
// the same way: they are equal, or the words of one end with all the words
// of the other, as currentMutableState and targetCluster qualify
// mutableState and cluster with the role the value plays.
func sameConcept(first, second string) bool {
	shorter, longer := syntax.SplitWords(first), syntax.SplitWords(second)
	if len(shorter) > len(longer) {
		shorter, longer = longer, shorter
	}
	return slices.Equal(shorter, longer[len(longer)-len(shorter):])
}

// distinctRoles reports whether two parameter names qualify the same tail
// of the type's name with different roles, as minVersionedTransition and
// currentVersionedTransition do for a VersionedTransition, or schedulerRef
// and invokerRef for a ComponentRef: both end with the same words, which end
// the type's name, and their qualifiers start with different words, neither
// an abbreviation of the other. parentExecutionInfo and parentInfo share
// their role and name it differently; nsEntry abbreviates namespaceEntry.
// Names that end with all the words of the other are sameConcept's case, so
// both have a qualifier here.
func distinctRoles(first, second, typeName string) bool {
	one, other, typeWords := syntax.SplitWords(first), syntax.SplitWords(second), syntax.SplitWords(typeName)
	tail := 0
	for tail < min(len(one), len(other)) && one[len(one)-1-tail] == other[len(other)-1-tail] {
		tail++
	}
	for tail > 0 && !slices.Equal(one[len(one)-tail:], typeWords[max(len(typeWords)-tail, 0):]) {
		tail--
	}
	if tail == 0 {
		return false
	}
	return !abbreviates(one[0], other[0]) && !abbreviates(other[0], one[0])
}

// abbreviates reports whether short abbreviates word: it starts with the
// same letter and its letters appear in word in order, as ns does for
// namespace and exec for execution. A word abbreviates itself.
func abbreviates(short, word string) bool {
	if short[0] != word[0] {
		return false
	}
	rest := word
	for _, char := range short {
		index := strings.IndexRune(rest, char)
		if index < 0 {
			return false
		}
		rest = rest[index+1:]
	}
	return true
}
