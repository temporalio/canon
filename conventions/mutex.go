package conventions

import (
	"github.com/temporalio/lintx/internal/rule"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const (
	muField       = "mu"
	lockedSuffix  = "Locked"
	rlockedSuffix = "RLocked"
	lockMethod    = "Lock"
	rlockMethod   = "RLock"
	unlockMethod  = "Unlock"
	runlockMethod = "RUnlock"
)

func mutexRules() []goRule {
	return []goRule{
		muEmbeddedMutexRule(),
		muNamedMutexRule(),
		muGuardedInsideRule(),
		muUnguardedOutsideRule(),
		muReadNeedsLockRule(),
		muWriteNeedsLockRule(),
		lockedCallerRule(),
		rlockedCallerRule(),
		lockedNoRelockRule(),
		lockedSuffixEarnedRule(),
		lockUnlockPairedRule(),
	}
}

// muEmbeddedMutexRule describes the rule that a struct's mutex is embedded, unnamed, in a field named mu of anonymous struct type.
func muEmbeddedMutexRule() goRule {
	return goRule{
		info:  rule.Info{ID: "mutex-embedded-in-mu", Source: conventionSource, Class: rule.Style, Family: "concurrency", Summary: "a struct's mutex is embedded, unnamed, in a field named mu of anonymous struct type"},
		doc:   "Flags an embedded sync.Mutex or sync.RWMutex in any struct that is not the anonymous struct type of a field named mu.",
		check: checkEmbeddedMutex,
	}
}

// muNamedMutexRule describes the rule that no named mutex fields.
func muNamedMutexRule() goRule {
	return goRule{
		info:  rule.Info{ID: "no-named-mutex", Source: conventionSource, Class: rule.Style, Family: "concurrency", Summary: "no named mutex fields"},
		doc:   "Flags every named struct field of type sync.Mutex, sync.RWMutex, or a pointer to either.",
		check: checkNamedMutex,
	}
}

// muGuardedInsideRule describes the rule that every field the mutex guards is inside mu.
func muGuardedInsideRule() goRule {
	return goRule{
		info: rule.Info{ID: "guarded-fields-in-mu", Source: conventionSource, Class: rule.Bug, Family: "concurrency", Summary: "every field the mutex guards is inside mu"},
		doc: "Flags a write to a field of the receiver outside mu, in a method that locks the receiver's mu " +
			"and writes after the Lock call: a field written under the lock is guarded by it.",
		check: checkGuardedInside,
	}
}

// muUnguardedOutsideRule describes the rule that unguarded, immutable fields are outside mu.
func muUnguardedOutsideRule() goRule {
	return goRule{
		info: rule.Info{ID: "unguarded-fields-outside-mu", Source: conventionSource, Class: rule.Style, Family: "concurrency", Summary: "unguarded, immutable fields are outside mu"},
		doc: "Flags a field of basic type inside mu that the package never writes outside functions named " +
			"New or new, alone or followed by an upper-case letter. Writes are assignments, increments and taking the field's address.",
		check: checkUnguardedOutside,
	}
}

// muReadNeedsLockRule describes the rule that a function that reads x.mu.<field> locks x.mu or ends in Locked or RLocked.
func muReadNeedsLockRule() goRule {
	return goRule{
		info: rule.Info{ID: "mu-read-needs-lock", Source: conventionSource, Class: rule.Bug, Family: "concurrency", Summary: "a function that reads x.mu.<field> locks x.mu or ends in Locked or RLocked"},
		doc: "Flags the first read of a field x.mu.<field> in a function that neither calls x.mu.Lock() or " +
			"x.mu.RLock() nor has a Locked or RLocked suffix. Methods of a mu that is the mutex itself, such as " +
			"x.mu.TryLock(), are not reads. Constructors (New or new, alone or followed by an upper-case letter) are " +
			"exempt: they set up an object no other goroutine can see yet.",
		check: checkReadNeedsLock,
	}
}

// muWriteNeedsLockRule describes the rule that a function that writes x.mu.<field> calls x.mu.Lock() or ends in Locked.
func muWriteNeedsLockRule() goRule {
	return goRule{
		info: rule.Info{ID: "mu-write-needs-lock", Source: conventionSource, Class: rule.Bug, Family: "concurrency", Summary: "a function that writes x.mu.<field> calls x.mu.Lock() or ends in Locked"},
		doc: "Flags the first write to x.mu.<field> in a function that neither calls x.mu.Lock() nor has a Locked " +
			"suffix. RLocked is not enough. Constructors (New or new, alone or followed by an upper-case letter) are " +
			"exempt: they set up an object no other goroutine can see yet.",
		check: checkWriteNeedsLock,
	}
}

// lockedCallerRule describes the rule that a *Locked function is called only while holding the write lock.
func lockedCallerRule() goRule {
	return goRule{
		info: rule.Info{ID: "locked-caller-holds-lock", Source: conventionSource, Class: rule.Bug, Family: "concurrency", Summary: "a *Locked function is called only while holding the write lock"},
		doc: "Flags a call to a function or method whose name ends in Locked but not RLocked, from a function that " +
			"neither takes a write lock (x.mu.Lock(), Lock on any sync.Mutex, sync.RWMutex or sync.Locker, " +
			"embedded or not, or a call of a lock helper of the package, such as a wLock that locks and returns " +
			"without unlocking) nor is itself *Locked. A function literal called in place, deferred or " +
			"assigned to a local variable is part of its enclosing function; one the function hands off " +
			"(passes as an argument, puts in a composite literal, returns, sends, or stores in a field, " +
			"element or pointee) is a callback that runs under its eventual caller's lock, and calls in it " +
			"are not flagged. " +
			"Predicates named Locked, IsLocked or isLocked report a lock's state and carry no lock suffix; " +
			"neither do Test, Benchmark and Fuzz functions, nor Test methods of test suites, in test files. " +
			"A call of a function or method with no mutex in reach (no receiver, parameter or package " +
			"variable that is, holds or points to a sync.Mutex, sync.RWMutex or sync.Locker) is not flagged: " +
			"there is no lock its caller could hold, such as for a store's txExecuteShardLocked that takes a " +
			"database row lock itself; the suffix is locked-suffix-earned's concern.",
		check: checkLockedCaller,
	}
}

// rlockedCallerRule describes the rule that a *RLocked function is called only while holding either lock.
func rlockedCallerRule() goRule {
	return goRule{
		info: rule.Info{ID: "rlocked-caller-holds-lock", Source: conventionSource, Class: rule.Bug, Family: "concurrency", Summary: "a *RLocked function is called only while holding either lock"},
		doc: "Flags a call to a function or method whose name ends in RLocked, from a function that takes no lock " +
			"(x.mu.Lock() or x.mu.RLock(), Lock or RLock on any sync mutex or sync.Locker, or a lock helper of " +
			"the package as for locked-caller) and is neither *Locked nor *RLocked. Callees with no mutex in " +
			"reach, and calls in function literals the function hands off as callbacks, are not flagged, as " +
			"for locked-caller.",
		check: checkRLockedCaller,
	}
}

// lockedNoRelockRule describes the rule that a *Locked or *RLocked method does not lock or unlock its own receiver's mu.
func lockedNoRelockRule() goRule {
	return goRule{
		info:  rule.Info{ID: "locked-no-relock", Source: conventionSource, Class: rule.Bug, Family: "concurrency", Summary: "a *Locked or *RLocked method does not lock or unlock its own receiver's mu"},
		doc:   "Flags r.mu.Lock, RLock, Unlock and RUnlock calls inside a method named *Locked or *RLocked whose receiver is r.",
		check: checkNoRelock,
	}
}

// lockedSuffixEarnedRule describes the rule that a function with the Locked or RLocked suffix touches fields inside mu.
func lockedSuffixEarnedRule() goRule {
	return goRule{
		info: rule.Info{ID: "locked-suffix-earned", Source: conventionSource, Class: rule.Style, Family: "concurrency", Summary: "a function with the Locked or RLocked suffix touches fields inside mu"},
		doc: "Flags a *Locked or *RLocked function that neither accesses an x.mu.<field>, nor accesses a field of " +
			"a struct that holds a sync.Mutex or sync.RWMutex directly and has no mu field (its fields beside " +
			"the mutex are the guarded ones), nor calls another *Locked or *RLocked function. Test, Benchmark " +
			"and Fuzz functions, and Test methods of test suites, in test files, and predicates named Locked, " +
			"IsLocked or isLocked, have no lock suffix. A method implementing an interface method of the same " +
			"name, of the package or a package it imports, is not flagged: the interface's contract chose the " +
			"name and its caller holds the lock. A function with no mutex in reach is flagged here, once, " +
			"rather than at its call sites by locked-caller.",
		check: checkSuffixEarned,
	}
}

// lockUnlockPairedRule describes the rule that every Lock() or RLock() has a matching Unlock() or RUnlock().
func lockUnlockPairedRule() goRule {
	return goRule{
		info:  rule.Info{ID: "lock-unlock-paired", Source: conventionSource, Class: rule.Bug, Family: "concurrency", Summary: "every Lock() or RLock() has a matching Unlock() or RUnlock()"},
		doc:   "Flags x.mu.Lock() or x.mu.RLock() in a function that has no x.mu.Unlock() or x.mu.RUnlock() call, deferred or not, for the same x.",
		check: checkLockPaired,
	}
}

func isMutex(t types.Type) bool {
	named := syntax.NamedOf(t)
	if named == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != syncPackage {
		return false
	}
	name := named.Obj().Name()
	return name == "Mutex" || name == "RWMutex"
}

func eachStruct(pass *analysis.Pass, visit func(*ast.StructType)) {
	for _, file := range syntax.Handwritten(pass.Files) {
		ast.Inspect(file, func(n ast.Node) bool {
			if structType, ok := n.(*ast.StructType); ok {
				visit(structType)
			}
			return true
		})
	}
}

func checkEmbeddedMutex(pass *analysis.Pass) {
	allowed := map[*ast.StructType]bool{}
	eachStruct(pass, func(structType *ast.StructType) {
		for _, field := range structType.Fields.List {
			inner, ok := field.Type.(*ast.StructType)
			if ok && len(field.Names) == 1 && field.Names[0].Name == muField {
				allowed[inner] = true
			}
		}
	})
	eachStruct(pass, func(structType *ast.StructType) {
		for _, field := range structType.Fields.List {
			if len(field.Names) == 0 && isMutex(pass.TypesInfo.TypeOf(field.Type)) && !allowed[structType] {
				pass.Reportf(field.Pos(), "embed the mutex in a field named mu of anonymous struct type")
			}
		}
	})
}

func checkNamedMutex(pass *analysis.Pass) {
	eachStruct(pass, func(structType *ast.StructType) {
		for _, field := range structType.Fields.List {
			if !isMutex(pass.TypesInfo.TypeOf(field.Type)) {
				continue
			}
			for _, name := range field.Names {
				pass.Reportf(name.Pos(), "mutex field %s must be embedded, unnamed, in a mu struct", name.Name)
			}
		}
	})
}

// muCall is a call such as x.mu.Lock().
type muCall struct {
	receiver string
	method   string
	pos      token.Pos
}

// asMuCall recognizes x.mu.Lock(), x.mu.RLock(), x.mu.Unlock() and
// x.mu.RUnlock().
func asMuCall(node ast.Node) (muCall, bool) {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return muCall{}, false
	}
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !isLockMethod(method.Sel.Name) {
		return muCall{}, false
	}
	mu, ok := method.X.(*ast.SelectorExpr)
	if !ok || mu.Sel.Name != muField {
		return muCall{}, false
	}
	return muCall{receiver: types.ExprString(mu.X), method: method.Sel.Name, pos: call.Pos()}, true
}

func isLockMethod(name string) bool {
	switch name {
	case lockMethod, rlockMethod, unlockMethod, runlockMethod:
		return true
	}
	return false
}

// muAccess is an access to a field inside mu, such as x.mu.model.
type muAccess struct {
	receiver string
	field    *ast.SelectorExpr
	write    bool
}

// asMuField recognizes x.mu.<field> for a field other than the mutex.
func asMuField(node ast.Node) (*ast.SelectorExpr, string, bool) {
	selector, ok := node.(*ast.SelectorExpr)
	if !ok || isLockMethod(selector.Sel.Name) {
		return nil, "", false
	}
	mu, ok := selector.X.(*ast.SelectorExpr)
	if !ok || mu.Sel.Name != muField {
		return nil, "", false
	}
	return selector, types.ExprString(mu.X), true
}

// writtenSelector returns the selector at the root of an assigned
// expression such as x.f, x.f[k] or x.f.g.
func writtenSelectors(lhs ast.Expr) []*ast.SelectorExpr {
	var selectors []*ast.SelectorExpr
	for expr := ast.Unparen(lhs); expr != nil; {
		switch e := expr.(type) {
		case *ast.SelectorExpr:
			selectors = append(selectors, e)
			expr = ast.Unparen(e.X)
		case *ast.IndexExpr:
			expr = ast.Unparen(e.X)
		case *ast.StarExpr:
			expr = ast.Unparen(e.X)
		default:
			expr = nil
		}
	}
	return selectors
}

// writes returns the selectors written by assignments, increments and
// address-of expressions in node.
func writes(node ast.Node) map[*ast.SelectorExpr]bool {
	written := map[*ast.SelectorExpr]bool{}
	mark := func(expr ast.Expr) {
		for _, selector := range writtenSelectors(expr) {
			written[selector] = true
		}
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range stmt.Lhs {
				mark(lhs)
			}
		case *ast.IncDecStmt:
			mark(stmt.X)
		case *ast.UnaryExpr:
			if stmt.Op == token.AND {
				mark(stmt.X)
			}
		}
		return true
	})
	return written
}

// lockFacts summarizes how a function uses mu.
type lockFacts struct {
	calls    []muCall
	accesses []muAccess
	callees  []*ast.CallExpr
	// syncLocks are the methods, Lock, RLock, Unlock or RUnlock, the
	// function calls on a sync.Mutex, sync.RWMutex or sync.Locker, wherever
	// it is held.
	syncLocks []string
}

// syncLockMethods maps the sync locking and unlocking methods to their
// names.
func syncLockMethods() map[string]string {
	return map[string]string{
		"sync.Mutex.Lock":      lockMethod,
		"sync.RWMutex.Lock":    lockMethod,
		"sync.RWMutex.RLock":   rlockMethod,
		"sync.Locker.Lock":     lockMethod,
		"sync.Mutex.Unlock":    unlockMethod,
		"sync.RWMutex.Unlock":  unlockMethod,
		"sync.RWMutex.RUnlock": runlockMethod,
		"sync.Locker.Unlock":   unlockMethod,
	}
}

func factsOf(pass *analysis.Pass, fn *ast.FuncDecl) lockFacts {
	var facts lockFacts
	written := writes(fn.Body)
	locking := syncLockMethods()
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		if call, ok := asMuCall(node); ok {
			facts.calls = append(facts.calls, call)
		}
		if selector, receiver, ok := asMuField(node); ok && isFieldSelection(pass, selector) {
			facts.accesses = append(facts.accesses, muAccess{receiver: receiver, field: selector, write: written[selector]})
		}
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if callee := calleeFunc(pass, call); callee != nil && locking[funcPath(callee)] != "" {
			facts.syncLocks = append(facts.syncLocks, locking[funcPath(callee)])
		}
		if suffixOf(syntax.CalleeName(call)) != noSuffix {
			facts.callees = append(facts.callees, call)
		}
		return true
	})
	return facts
}

// isFieldSelection reports whether selector selects a field, not a method
// such as the mutex's TryLock.
func isFieldSelection(pass *analysis.Pass, selector *ast.SelectorExpr) bool {
	selection := pass.TypesInfo.Selections[selector]
	return selection != nil && selection.Kind() == types.FieldVal
}

// holds reports whether the function calls receiver.mu.<method>(). An
// empty receiver matches any receiver.
func (f lockFacts) holds(receiver string, methods ...string) bool {
	for _, call := range f.calls {
		if receiver != "" && call.receiver != receiver {
			continue
		}
		for _, method := range methods {
			if call.method == method {
				return true
			}
		}
	}
	return false
}

// holdsAny reports whether the function takes a lock with one of the
// methods, through x.mu or on any sync mutex.
func (f lockFacts) holdsAny(methods ...string) bool {
	return f.holds("", methods...) || slices.ContainsFunc(f.syncLocks, func(method string) bool {
		return slices.Contains(methods, method)
	})
}

// lockHelpers returns the functions and methods of the package that take a
// lock and return holding it, such as a wLock method wrapping
// s.rwLock.Lock() with metrics, or that release one their caller holds, such
// as wUnlock, mapped to what they do: Lock or RLock when they call a sync
// lock method, or another such helper, and release nothing; Unlock or
// RUnlock when they release and take nothing.
func lockHelpers(pass *analysis.Pass) map[types.Object]string {
	helpers := map[types.Object]string{}
	decls := syntax.FuncDecls(syntax.Handwritten(pass.Files))
	for changed := true; changed; {
		changed = false
		for _, fn := range decls {
			object := pass.TypesInfo.Defs[fn.Name]
			if helpers[object] != "" {
				continue
			}
			if effect := lockEffect(pass, fn, helpers); effect != "" {
				helpers[object], changed = effect, true
			}
		}
	}
	return helpers
}

// lockEffect returns what fn does to a lock its caller sees: the one sync
// locking method, or the first of Lock and RLock, or of Unlock and RUnlock,
// it calls, directly or through a helper, when it does not also call the
// opposite kind; or "".
func lockEffect(pass *analysis.Pass, fn *ast.FuncDecl, helpers map[types.Object]string) string {
	facts := factsOf(pass, fn)
	taken := takenLocks(pass, fn, facts, helpers)
	for _, call := range facts.calls {
		taken = append(taken, call.method)
	}
	locks := slices.ContainsFunc(taken, func(method string) bool { return method == lockMethod || method == rlockMethod })
	unlocks := slices.ContainsFunc(taken, func(method string) bool { return method == unlockMethod || method == runlockMethod })
	for _, method := range []string{lockMethod, rlockMethod, unlockMethod, runlockMethod} {
		if locks != unlocks && slices.Contains(taken, method) {
			return method
		}
	}
	return ""
}

// takenLocks returns the sync locking and unlocking methods fn calls, with
// what each call of a lock helper does.
func takenLocks(pass *analysis.Pass, fn *ast.FuncDecl, facts lockFacts, helpers map[types.Object]string) []string {
	taken := slices.Clone(facts.syncLocks)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if callee := calleeFunc(pass, call); callee != nil && helpers[callee] != "" {
				taken = append(taken, helpers[callee])
			}
		}
		return true
	})
	return taken
}

// withHelpers returns facts with the locks fn takes through lock helpers
// added to its sync locks.
func withHelpers(pass *analysis.Pass, fn *ast.FuncDecl, facts lockFacts, helpers map[types.Object]string) lockFacts {
	facts.syncLocks = takenLocks(pass, fn, facts, helpers)
	return facts
}

type suffix int

const (
	noSuffix suffix = iota
	lockedName
	rlockedName
)

// suffixOf returns the lock suffix of a function name. A predicate named
// Locked, IsLocked or isLocked (or RLocked likewise) reports a lock's state
// rather than requiring the lock, so it has no suffix.
func suffixOf(name string) suffix {
	found := noSuffix
	stem := name
	switch {
	case strings.HasSuffix(name, rlockedSuffix):
		found, stem = rlockedName, strings.TrimSuffix(name, rlockedSuffix)
	case strings.HasSuffix(name, lockedSuffix):
		found, stem = lockedName, strings.TrimSuffix(name, lockedSuffix)
	}
	if slices.Contains([]string{"", "Is", "is"}, stem) {
		return noSuffix
	}
	return found
}

// testEntryPrefixes start the names of the functions go test runs.
func testEntryPrefixes() []string {
	return []string{"Test", "Benchmark", "Fuzz"}
}

// declaredSuffix returns the lock suffix of a declared function. A Test,
// Benchmark or Fuzz function in a test file, or a Test method of a test
// suite there, is called by go test or the suite runner, not by code holding
// a lock, so it has none.
func declaredSuffix(pass *analysis.Pass, fn *ast.FuncDecl) suffix {
	if (fn.Recv == nil || isTestSuite(receiverType(pass, fn))) && strings.HasSuffix(fileName(pass, fn), "_test.go") &&
		slices.ContainsFunc(testEntryPrefixes(), func(prefix string) bool { return strings.HasPrefix(fn.Name.Name, prefix) }) {
		return noSuffix
	}
	return suffixOf(fn.Name.Name)
}

// isConstructor reports whether a function is a constructor: named New or
// new, alone or followed by an upper-case letter. A constructor sets up an
// object no other goroutine can see yet, so it needs no lock.
func isConstructor(fn *ast.FuncDecl) bool {
	for _, prefix := range []string{newPrefix, unexportedNew} {
		if rest, ok := strings.CutPrefix(fn.Name.Name, prefix); ok {
			return rest == "" || unicode.IsUpper([]rune(rest)[0])
		}
	}
	return false
}

func checkReadNeedsLock(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if declaredSuffix(pass, fn) != noSuffix || isConstructor(fn) {
			continue
		}
		facts := factsOf(pass, fn)
		reported := map[string]bool{}
		for _, access := range facts.accesses {
			if access.write || reported[access.receiver] || facts.holds(access.receiver, lockMethod, rlockMethod) {
				continue
			}
			reported[access.receiver] = true
			pass.Reportf(access.field.Pos(), "%s reads %s without locking %s.mu; lock it or name the function *RLocked",
				fn.Name.Name, types.ExprString(access.field), access.receiver)
		}
	}
}

func checkWriteNeedsLock(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if declaredSuffix(pass, fn) == lockedName || isConstructor(fn) {
			continue
		}
		facts := factsOf(pass, fn)
		reported := map[string]bool{}
		for _, access := range facts.accesses {
			if !access.write || reported[access.receiver] || facts.holds(access.receiver, lockMethod) {
				continue
			}
			reported[access.receiver] = true
			pass.Reportf(access.field.Pos(), "%s writes %s without the write lock on %s.mu; lock it or name the function *Locked",
				fn.Name.Name, types.ExprString(access.field), access.receiver)
		}
	}
}

// syncPackage is the import path of the package declaring the mutexes.
const syncPackage = "sync"

// mutexGuarded reports whether a lock suffix on fn can name a mutex its
// caller holds: its receiver or a parameter holds a sync.Mutex or
// sync.RWMutex (directly, in a struct field it holds or points to, or
// embedded) or is a sync.Locker, or its package declares a variable holding
// one. A function with no mutex in reach, such as a store's
// txExecuteShardLocked that takes a database row lock inside its own
// transaction, asks its callers for no lock they could hold.
func mutexGuarded(fn *types.Func) bool {
	signature := fn.Signature()
	var reachable []types.Type
	if recv := signature.Recv(); recv != nil {
		reachable = append(reachable, recv.Type())
	}
	for param := range signature.Params().Variables() {
		reachable = append(reachable, param.Type())
	}
	if fn.Pkg() != nil {
		scope := fn.Pkg().Scope()
		for _, name := range scope.Names() {
			if variable, ok := scope.Lookup(name).(*types.Var); ok {
				reachable = append(reachable, variable.Type())
			}
		}
	}
	seen := map[types.Type]bool{}
	return slices.ContainsFunc(reachable, func(t types.Type) bool { return holdsMutex(t, seen) })
}

// holdsMutex reports whether t is, holds or points to a sync.Mutex,
// sync.RWMutex or sync.Locker, through struct fields.
func holdsMutex(t types.Type, seen map[types.Type]bool) bool {
	t = types.Unalias(t)
	if pointer, ok := t.(*types.Pointer); ok {
		t = types.Unalias(pointer.Elem())
	}
	if seen[t] {
		return false
	}
	seen[t] = true
	if named := syntax.NamedOf(t); isMutex(t) || named != nil && named.Obj().Pkg() != nil &&
		named.Obj().Pkg().Path() == syncPackage && named.Obj().Name() == "Locker" {
		return true
	}
	structType, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for field := range structType.Fields() {
		if holdsMutex(field.Type(), seen) {
			return true
		}
	}
	return false
}

// isGuardedSuffixCall reports whether call calls a function with the given
// suffix whose suffix can name a held mutex: a function value, or a function
// or method with a mutex in reach (see mutexGuarded).
func isGuardedSuffixCall(pass *analysis.Pass, call *ast.CallExpr, want suffix) bool {
	if suffixOf(syntax.CalleeName(call)) != want {
		return false
	}
	callee := calleeFunc(pass, call)
	return callee == nil || mutexGuarded(callee)
}

// handedOff returns the function literals in body that the function hands to
// other code instead of running: passed as an argument, put in a composite
// literal, returned, sent on a channel or stored in a field, element or
// pointee. Such a callback runs when its holder calls it, under whatever lock
// that caller holds, not the one its enclosing function holds. A literal
// called in place, deferred, or assigned to a local variable is part of its
// enclosing function.
func handedOff(body *ast.BlockStmt) []*ast.FuncLit {
	var literals []*ast.FuncLit
	add := func(exprs ...ast.Expr) {
		for _, expr := range exprs {
			if literal, ok := ast.Unparen(expr).(*ast.FuncLit); ok {
				literals = append(literals, literal)
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			add(node.Args...)
		case *ast.CompositeLit:
			for _, element := range node.Elts {
				if pair, ok := element.(*ast.KeyValueExpr); ok {
					element = pair.Value
				}
				add(element)
			}
		case *ast.ReturnStmt:
			add(node.Results...)
		case *ast.SendStmt:
			add(node.Value)
		case *ast.AssignStmt:
			for i, lhs := range node.Lhs {
				if _, local := ast.Unparen(lhs).(*ast.Ident); !local && i < len(node.Rhs) {
					add(node.Rhs[i])
				}
			}
		}
		return true
	})
	return literals
}

// runsInPlace reports whether call runs as part of its enclosing function
// rather than inside a callback the function hands off (see handedOff).
func runsInPlace(call *ast.CallExpr, handed []*ast.FuncLit) bool {
	return !slices.ContainsFunc(handed, func(literal *ast.FuncLit) bool {
		return literal.Pos() <= call.Pos() && call.End() <= literal.End()
	})
}

func checkLockedCaller(pass *analysis.Pass) {
	helpers := lockHelpers(pass)
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		facts := withHelpers(pass, fn, factsOf(pass, fn), helpers)
		if declaredSuffix(pass, fn) == lockedName || facts.holdsAny(lockMethod) {
			continue
		}
		handed := handedOff(fn.Body)
		for _, call := range facts.callees {
			if runsInPlace(call, handed) && isGuardedSuffixCall(pass, call, lockedName) {
				pass.Reportf(call.Pos(), "%s is called without holding the write lock", syntax.CalleeName(call))
			}
		}
	}
}

func checkRLockedCaller(pass *analysis.Pass) {
	helpers := lockHelpers(pass)
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		facts := withHelpers(pass, fn, factsOf(pass, fn), helpers)
		if declaredSuffix(pass, fn) != noSuffix || facts.holdsAny(lockMethod, rlockMethod) {
			continue
		}
		handed := handedOff(fn.Body)
		for _, call := range facts.callees {
			if runsInPlace(call, handed) && isGuardedSuffixCall(pass, call, rlockedName) {
				pass.Reportf(call.Pos(), "%s is called without holding a lock", syntax.CalleeName(call))
			}
		}
	}
}

func checkNoRelock(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		receiver := receiverName(fn)
		if receiver == "" || declaredSuffix(pass, fn) == noSuffix {
			continue
		}
		for _, call := range factsOf(pass, fn).calls {
			if call.receiver == receiver {
				pass.Reportf(call.pos, "%s must not call %s.mu.%s: its caller holds the lock", fn.Name.Name, receiver, call.method)
			}
		}
	}
}

func checkSuffixEarned(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if declaredSuffix(pass, fn) == noSuffix || implementsInterfaceMethod(pass, fn) {
			continue
		}
		facts := factsOf(pass, fn)
		if len(facts.accesses) == 0 && len(facts.callees) == 0 && !touchesUngroupedGuarded(pass, fn) {
			pass.Reportf(fn.Name.Pos(), "%s has a lock suffix but touches no field inside mu", fn.Name.Name)
		}
	}
}

// implementsInterfaceMethod reports whether fn is a method its type has in
// order to implement an interface, of the package or of a package it imports,
// with a method of that name: the interface's contract chose the name, and an
// implementation that guards nothing of its own still runs under the lock
// its caller holds.
func implementsInterfaceMethod(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Recv == nil {
		return false
	}
	// A method's receiver is always a named type or a pointer to one.
	receiver := types.NewPointer(syntax.NamedOf(receiverType(pass, fn)))
	scopes := []*types.Scope{pass.Pkg.Scope()}
	for _, imported := range pass.Pkg.Imports() {
		scopes = append(scopes, imported.Scope())
	}
	for _, scope := range scopes {
		for _, name := range scope.Names() {
			typeName, ok := scope.Lookup(name).(*types.TypeName)
			if !ok {
				continue
			}
			iface, ok := typeName.Type().Underlying().(*types.Interface)
			if !ok || iface.Empty() {
				continue
			}
			method, _, _ := types.LookupFieldOrMethod(iface, false, typeName.Pkg(), fn.Name.Name)
			if method != nil && types.Implements(receiver, iface) {
				return true
			}
		}
	}
	return false
}

// touchesUngroupedGuarded reports whether fn accesses a field, other than
// a mutex, of a struct that holds a mutex directly and has no mu field: such
// a struct keeps its guarded fields beside the mutex rather than inside mu.
func touchesUngroupedGuarded(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		selector, ok := n.(*ast.SelectorExpr)
		if !ok {
			return !found
		}
		selection := pass.TypesInfo.Selections[selector]
		found = found || selection != nil && selection.Kind() == types.FieldVal &&
			!isMutex(selection.Type()) && holdsMutexDirectly(selection.Recv())
		return !found
	})
	return found
}

// holdsMutexDirectly reports whether the struct t refers to has a mutex
// field, embedded or named (even one named mu), and no mu field grouping
// fields in a struct.
func holdsMutexDirectly(t types.Type) bool {
	// t is the receiver of a field selection, so always a struct.
	structType := structOf(t)
	holds := false
	for field := range structType.Fields() {
		mutex := isMutex(field.Type())
		if field.Name() == muField && !mutex && structOf(field.Type()) != nil {
			return false
		}
		holds = holds || mutex
	}
	return holds
}

func checkLockPaired(pass *analysis.Pass) {
	unlockFor := map[string]string{lockMethod: unlockMethod, rlockMethod: runlockMethod}
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		facts := factsOf(pass, fn)
		for _, call := range facts.calls {
			unlock, isLock := unlockFor[call.method]
			if isLock && !facts.holds(call.receiver, unlock) {
				pass.Reportf(call.pos, "%s.mu.%s has no matching %s", call.receiver, call.method, unlock)
			}
		}
	}
}

func checkGuardedInside(pass *analysis.Pass) {
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		receiver := receiverName(fn)
		if receiver == "" || !hasField(receiverType(pass, fn), muField) {
			continue
		}
		lockedAt := token.NoPos
		for _, call := range factsOf(pass, fn).calls {
			if call.receiver == receiver && call.method == lockMethod && lockedAt == token.NoPos {
				lockedAt = call.pos
			}
		}
		if lockedAt == token.NoPos {
			continue
		}
		for selector := range writes(fn.Body) {
			owner, ok := selector.X.(*ast.Ident)
			if ok && owner.Name == receiver && selector.Sel.Name != muField && selector.Pos() > lockedAt {
				pass.Reportf(selector.Pos(), "%s is written under %s.mu's lock; move it inside mu", selector.Sel.Name, receiver)
			}
		}
	}
}

func checkUnguardedOutside(pass *analysis.Pass) {
	candidates := map[*types.Var]*ast.Ident{}
	eachStruct(pass, func(structType *ast.StructType) {
		for _, field := range structType.Fields.List {
			inner, ok := field.Type.(*ast.StructType)
			if !ok || len(field.Names) != 1 || field.Names[0].Name != muField {
				continue
			}
			for _, guarded := range inner.Fields.List {
				for _, name := range guarded.Names {
					object, _ := pass.TypesInfo.Defs[name].(*types.Var)
					if _, basic := object.Type().Underlying().(*types.Basic); basic {
						candidates[object] = name
					}
				}
			}
		}
	})
	for _, fn := range syntax.FuncDecls(syntax.Handwritten(pass.Files)) {
		if isConstructor(fn) {
			continue
		}
		for selector := range writes(fn.Body) {
			if object, ok := pass.TypesInfo.Uses[selector.Sel].(*types.Var); ok {
				delete(candidates, object)
			}
		}
	}
	for _, name := range candidates {
		pass.Reportf(name.Pos(), "%s is never written after construction; move it outside mu", name.Name)
	}
}
