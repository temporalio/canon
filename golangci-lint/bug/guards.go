package bug

import (
	"go/token"

	"golang.org/x/tools/go/ssa"
)

// possibleLengths describes a range of lengths that would make the index unsafe.
// Nil slices are tracked separately because some parsers only return length zero when nil.
type possibleLengths struct {
	min, max int64
	isNil    bool
}

type indexPath struct {
	block   *ssa.BasicBlock
	slice   ssa.Value
	lengths possibleLengths
}

func unguardedParser(read *ssa.BasicBlock, value ssa.Value, index int64, parsers map[*ssa.Call]parsedSlice) string {
	value = sliceValue(value)
	pending := []indexPath{
		{block: read, slice: value, lengths: possibleLengths{max: index}},
		{block: read, slice: value, lengths: possibleLengths{isNil: true}},
	}
	seen := make(map[indexPath]bool)
	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen[current] {
			continue
		}
		seen[current] = true

		if call, ok := current.slice.(*ssa.Call); ok && current.block == call.Block() {
			if parser := parsers[call]; parser.permits(current.lengths) {
				return parser.name
			}
			continue
		}
		phi, merged := current.slice.(*ssa.Phi)
		for i, predecessor := range current.block.Preds {
			incoming := current.slice
			if merged && phi.Block() == current.block {
				incoming = sliceValue(phi.Edges[i])
			}
			for _, lengths := range edgeLengths(predecessor, current.block, incoming, current.lengths) {
				pending = append(pending, indexPath{block: predecessor, slice: incoming, lengths: lengths})
			}
		}
	}
	return ""
}

func edgeLengths(from, to *ssa.BasicBlock, value ssa.Value, lengths possibleLengths) []possibleLengths {
	if len(from.Instrs) == 0 || len(from.Succs) != 2 || from.Succs[0] == from.Succs[1] {
		return []possibleLengths{lengths}
	}
	branch, ok := from.Instrs[len(from.Instrs)-1].(*ssa.If)
	if !ok {
		return []possibleLengths{lengths}
	}
	test, ok := branch.Cond.(*ssa.BinOp)
	if !ok {
		return []possibleLengths{lengths}
	}
	op := test.Op
	if from.Succs[0] != to {
		op = negateComparison(op)
	}

	if idiomsComparesNil(test.X, test.Y, value) || idiomsComparesNil(test.Y, test.X, value) {
		if (op == token.EQL && !lengths.isNil) || (op == token.NEQ && lengths.isNil) {
			return nil
		}
		return []possibleLengths{lengths}
	}

	bound := test.Y
	if !isLength(test.X, value) {
		if !isLength(test.Y, value) {
			return []possibleLengths{lengths}
		}
		op, bound = reverseComparison(op), test.X
	}
	limit, ok := staticInt(bound)
	if !ok {
		return []possibleLengths{lengths}
	}
	return lengths.compared(op, limit)
}

func (r possibleLengths) compared(op token.Token, limit int64) []possibleLengths {
	switch op {
	case token.LSS:
		if r.min >= limit {
			return nil
		}
		r.max = min(r.max, limit-1)
	case token.LEQ:
		r.max = min(r.max, limit)
	case token.GTR:
		if r.max <= limit {
			return nil
		}
		r.min = max(r.min, limit+1)
	case token.GEQ:
		r.min = max(r.min, limit)
	case token.EQL:
		r.min, r.max = max(r.min, limit), min(r.max, limit)
	case token.NEQ:
		if limit < r.min || limit > r.max {
			return []possibleLengths{r}
		}
		var remaining []possibleLengths
		if r.min < limit {
			remaining = append(remaining, possibleLengths{min: r.min, max: limit - 1, isNil: r.isNil})
		}
		if limit < r.max {
			remaining = append(remaining, possibleLengths{min: limit + 1, max: r.max, isNil: r.isNil})
		}
		return remaining
	}
	if r.min > r.max {
		return nil
	}
	return []possibleLengths{r}
}

func idiomsComparesNil(left, right, value ssa.Value) bool {
	constant, ok := right.(*ssa.Const)
	return ok && constant.IsNil() && sliceValue(left) == value
}

func isLength(expr, value ssa.Value) bool {
	call, ok := expr.(*ssa.Call)
	if !ok {
		return false
	}
	builtin, ok := call.Call.Value.(*ssa.Builtin)
	return ok && builtin.Name() == "len" && sliceValue(call.Call.Args[0]) == value
}

func reverseComparison(op token.Token) token.Token {
	return map[token.Token]token.Token{
		token.LSS: token.GTR, token.LEQ: token.GEQ,
		token.GTR: token.LSS, token.GEQ: token.LEQ,
		token.EQL: token.EQL, token.NEQ: token.NEQ,
	}[op]
}

func negateComparison(op token.Token) token.Token {
	return map[token.Token]token.Token{
		token.LSS: token.GEQ, token.LEQ: token.GTR,
		token.GTR: token.LEQ, token.GEQ: token.LSS,
		token.EQL: token.NEQ, token.NEQ: token.EQL,
	}[op]
}
