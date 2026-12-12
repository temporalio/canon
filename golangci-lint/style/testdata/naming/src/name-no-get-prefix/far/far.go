// Package far declares an interface that package getters imports only
// indirectly.
package far

// Faraway is out of the getters package's reach.
type Faraway interface {
	GetDistance() int // want `name the getter Distance, not GetDistance`
}
