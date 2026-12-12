package design

import (
	"go/build/constraint"
)

// mentionsTag reports whether expr mentions tag.
func mentionsTag(expr constraint.Expr, tag string) bool {
	switch expr := expr.(type) {
	case *constraint.NotExpr:
		return mentionsTag(expr.X, tag)
	case *constraint.AndExpr:
		return mentionsTag(expr.X, tag) || mentionsTag(expr.Y, tag)
	case *constraint.OrExpr:
		return mentionsTag(expr.X, tag) || mentionsTag(expr.Y, tag)
	}
	named, ok := expr.(*constraint.TagExpr)
	return ok && named.Tag == tag
}
