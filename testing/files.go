package testing

import (
	"go/build/constraint"
	"slices"
)

// constraintRequiresTag reports whether expr can be satisfied only with tag set: no
// assignment of the other tags it names makes it true while tag is unset.
// A negated tag, as in !race, is satisfied by leaving that tag unset.
func constraintRequiresTag(expr constraint.Expr, tag string) bool {
	if expr == nil {
		return false
	}
	if !couldEvaluateTo(expr, tag, true) {
		return true
	}
	others := slices.DeleteFunc(tagsOf(expr), func(name string) bool { return name == tag })
	// Repeated tags can make the tree check inconclusive. Bound the exact
	// search and treat inconclusive larger expressions as optional.
	const maxOtherTags = 16
	if len(others) > maxOtherTags {
		return false
	}
	bits := make(map[string]uint, len(others))
	for index, name := range others {
		bits[name] = 1 << index
	}
	for assignment := range uint(1) << len(others) {
		if expr.Eval(func(name string) bool { return assignment&bits[name] != 0 }) {
			return false
		}
	}
	return true
}

// couldEvaluateTo holds tag false and lets each occurrence of another tag
// vary independently. This can prove impossibility despite correlations.
func couldEvaluateTo(expr constraint.Expr, tag string, want bool) bool {
	switch expr := expr.(type) {
	case *constraint.TagExpr:
		return expr.Tag != tag || !want
	case *constraint.NotExpr:
		return couldEvaluateTo(expr.X, tag, !want)
	case *constraint.AndExpr:
		if want {
			return couldEvaluateTo(expr.X, tag, true) && couldEvaluateTo(expr.Y, tag, true)
		}
		return couldEvaluateTo(expr.X, tag, false) || couldEvaluateTo(expr.Y, tag, false)
	case *constraint.OrExpr:
		if want {
			return couldEvaluateTo(expr.X, tag, true) || couldEvaluateTo(expr.Y, tag, true)
		}
		return couldEvaluateTo(expr.X, tag, false) && couldEvaluateTo(expr.Y, tag, false)
	default:
		return true
	}
}

// tagsOf returns the tags expr names, once each.
func tagsOf(expr constraint.Expr) []string {
	var tags []string
	var visit func(constraint.Expr)
	visit = func(expr constraint.Expr) {
		switch expr := expr.(type) {
		case *constraint.NotExpr:
			visit(expr.X)
		case *constraint.AndExpr:
			visit(expr.X)
			visit(expr.Y)
		case *constraint.OrExpr:
			visit(expr.X)
			visit(expr.Y)
		case *constraint.TagExpr:
			if !slices.Contains(tags, expr.Tag) {
				tags = append(tags, expr.Tag)
			}
		}
	}
	visit(expr)
	return tags
}
