package syncsyntax

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/syntax"
)

const MuField = "mu"

const lockedSuffix = "Locked"

const rlockedSuffix = "RLocked"

const LockMethod = "Lock"

const RlockMethod = "RLock"

const UnlockMethod = "Unlock"

const RunlockMethod = "RUnlock"

func IsMutex(t types.Type) bool {
	named := syntax.NamedOf(t)
	if named == nil || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != SyncPackage {
		return false
	}
	name := named.Obj().Name()
	return name == "Mutex" || name == "RWMutex"
}

// muCall is a call such as x.mu.Lock().
type muCall struct {
	Receiver string
	Method   string
	Pos      token.Pos
}

// asMuCall recognizes x.mu.Lock(), x.mu.RLock(), x.mu.Unlock() and
// x.mu.RUnlock().
func asMuCall(node ast.Node) (muCall, bool) {
	call, ok := node.(*ast.CallExpr)
	if !ok {
		return muCall{}, false
	}
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !isLockOperation(method.Sel.Name) {
		return muCall{}, false
	}
	mu, ok := method.X.(*ast.SelectorExpr)
	if !ok || mu.Sel.Name != MuField {
		return muCall{}, false
	}
	return muCall{Receiver: types.ExprString(mu.X), Method: method.Sel.Name, Pos: call.Pos()}, true
}

func isLockOperation(name string) bool {
	switch name {
	case LockMethod, RlockMethod, UnlockMethod, RunlockMethod:
		return true
	}
	return false
}

// muAccess is an access to a field inside mu, such as x.mu.model.
type muAccess struct {
	Receiver string
	Field    *ast.SelectorExpr
	Write    bool
}

// asMuField recognizes x.mu.<field> for a field other than the mutex.
func asMuField(node ast.Node) (*ast.SelectorExpr, string, bool) {
	selector, ok := node.(*ast.SelectorExpr)
	if !ok || isLockOperation(selector.Sel.Name) {
		return nil, "", false
	}
	mu, ok := selector.X.(*ast.SelectorExpr)
	if !ok || mu.Sel.Name != MuField {
		return nil, "", false
	}
	return selector, types.ExprString(mu.X), true
}

// lockFacts summarizes how a function uses mu.
type LockFacts struct {
	Calls    []muCall
	Accesses []muAccess
	Callees  []*ast.CallExpr
	// syncLocks are the methods, Lock, RLock, Unlock or RUnlock, the
	// function calls on a sync.Mutex, sync.RWMutex or sync.Locker, wherever
	// it is held.
	SyncLocks []string
}

// syncLockMethods maps the sync locking and unlocking methods to their
// names.
func syncLockMethods() map[string]string {
	return map[string]string{
		"sync.Mutex.Lock":      LockMethod,
		"sync.RWMutex.Lock":    LockMethod,
		"sync.RWMutex.RLock":   RlockMethod,
		"sync.Locker.Lock":     LockMethod,
		"sync.Mutex.Unlock":    UnlockMethod,
		"sync.RWMutex.Unlock":  UnlockMethod,
		"sync.RWMutex.RUnlock": RunlockMethod,
		"sync.Locker.Unlock":   UnlockMethod,
	}
}

func FactsOf(pass *analysis.Pass, fn *ast.FuncDecl) LockFacts {
	var facts LockFacts
	written := syntax.Writes(fn.Body)
	locking := syncLockMethods()
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		if call, ok := asMuCall(node); ok {
			facts.Calls = append(facts.Calls, call)
		}
		if selector, receiver, ok := asMuField(node); ok && syntax.IsFieldSelection(pass, selector) {
			facts.Accesses = append(facts.Accesses, muAccess{Receiver: receiver, Field: selector, Write: written[selector]})
		}
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if callee := syntax.CallObject(pass, call); callee != nil && locking[syntax.FunctionPath(callee)] != "" {
			facts.SyncLocks = append(facts.SyncLocks, locking[syntax.FunctionPath(callee)])
		}
		if SuffixOf(syntax.CalleeName(call)) != NoSuffix {
			facts.Callees = append(facts.Callees, call)
		}
		return true
	})
	return facts
}

// holds reports whether the function calls receiver.mu.<method>(). An
// empty receiver matches any receiver.
func (f LockFacts) Holds(receiver string, methods ...string) bool {
	for _, call := range f.Calls {
		if receiver != "" && call.Receiver != receiver {
			continue
		}
		for _, method := range methods {
			if call.Method == method {
				return true
			}
		}
	}
	return false
}

// holdsAny reports whether the function takes a lock with one of the
// methods, through x.mu or on any sync mutex.
func (f LockFacts) HoldsAny(methods ...string) bool {
	return f.Holds("", methods...) || slices.ContainsFunc(f.SyncLocks, func(method string) bool {
		return slices.Contains(methods, method)
	})
}

type Suffix int

const (
	NoSuffix Suffix = iota
	LockedName
	RlockedName
)

// suffixOf returns the lock suffix of a function name. A predicate named
// Locked, IsLocked or isLocked (or RLocked likewise) reports a lock's state
// rather than requiring the lock, so it has no suffix.
func SuffixOf(name string) Suffix {
	found := NoSuffix
	stem := name
	switch {
	case strings.HasSuffix(name, rlockedSuffix):
		found, stem = RlockedName, strings.TrimSuffix(name, rlockedSuffix)
	case strings.HasSuffix(name, lockedSuffix):
		found, stem = LockedName, strings.TrimSuffix(name, lockedSuffix)
	}
	if slices.Contains([]string{"", "Is", "is"}, stem) {
		return NoSuffix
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
func DeclaredSuffix(pass *analysis.Pass, fn *ast.FuncDecl) Suffix {
	if (fn.Recv == nil || syntax.IsTestSuite(syntax.ReceiverType(pass, fn))) && strings.HasSuffix(syntax.FileName(pass, fn), "_test.go") &&
		slices.ContainsFunc(testEntryPrefixes(), func(prefix string) bool { return strings.HasPrefix(fn.Name.Name, prefix) }) {
		return NoSuffix
	}
	return SuffixOf(fn.Name.Name)
}

// syncPackage is the import path of the package declaring the mutexes.
const SyncPackage = "sync"
