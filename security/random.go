package security

import (
	"go/ast"
	"slices"

	"golang.org/x/tools/go/analysis"

	"github.com/temporalio/lintx/internal/rule"
	"github.com/temporalio/lintx/internal/syntax"
)

// contextNote says which values must be unpredictable, for both rules about
// math/rand.
const contextNote = "A value must be unpredictable when its name contains secret, token, password, " +
	"passwd, pwd, apikey, privatekey, accesskey, credential(s), hmac, mac, signature, otp, " +
	"csrf, nonce, salt, iv or session, or contains key and its type can hold key material: a " +
	"string, byte slice or array, interface, or type from crypto/* or golang.org/x/crypto. A " +
	"struct or number named a key, such as a shard or map key, is not key material, and neither is a key " +
	"right after fairness, routing, partition, shard, sharding, cache, sort, order, ordering, lookup, map, " +
	"dedup, dedupe, deduplication, idempotency, group, grouping, index, primary, foreign, bucket, priority, " +
	"search, join or hash, as in FairnessKey: it selects or orders something. A token " +
	"right after page, continuation, conflict, operation or branch is a cursor or reference, not a " +
	"secret. A function produces such a value when its name says so; a function named a key " +
	"must return possible key material."

// randReporter reports each call once, however many security contexts
// contain it.
type randReporter struct {
	pass     *analysis.Pass
	reported map[*ast.CallExpr]bool
}

// reportCalls reports the calls within node into math/rand or math/rand/v2
// for which match reports true. The diagnostic's text is built from the
// called function's name.
func (r randReporter) reportCalls(node ast.Node, match func(name string) bool, message func(name string) string) {
	ast.Inspect(node, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || r.reported[call] {
			return true
		}
		if name := calleeIn(r.pass, call, mathRand, mathRandV2); name != "" && match(name) {
			r.reported[call] = true
			r.pass.Report(analysis.Diagnostic{Pos: call.Pos(), Message: message(name)})
		}
		return true
	})
}

// seeders are the functions and methods that seed a generator.
func seeders() []string {
	return []string{"Seed", "NewSource", "NewPCG", "NewChaCha8"}
}

func newSeededRand() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: rule.AnalyzerName(seededRandID),
		Doc: syntax.Cite("do not seed random generators by hand for security purposes\n\n"+
			"In non-generated files, flags calls of Seed, NewSource, NewPCG and NewChaCha8 from "+
			"math/rand or math/rand/v2, whatever the seed, in the places "+
			"crypto-rand-for-secrets checks: inside a function that produces a value "+
			"that must be unpredictable, or in the value assigned to a name for one. Seeding "+
			"elsewhere, such as from the clock for backoff jitter or test data, is not for a "+
			"security purpose and is not flagged. "+contextNote, catalog(), seededRandID),
		Run: func(pass *analysis.Pass) (any, error) {
			reporter := randReporter{pass: pass, reported: map[*ast.CallExpr]bool{}}
			securityContexts(pass, func(node ast.Node, context string) {
				reporter.reportCalls(node, func(name string) bool { return slices.Contains(seeders(), name) }, func(name string) string {
					return name + " seeds a random generator by hand for " + context + "; use crypto/rand"
				})
			})
			return nil, nil
		},
	}
}
