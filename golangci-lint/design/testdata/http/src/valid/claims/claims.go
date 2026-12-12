// Package claims stands in for a token library whose Claims interface
// fixes the signature of Valid.
package claims

type Claims interface {
	Valid() error
}

func Parse(token string, claims Claims) error { return claims.Valid() }
