// A leading comment that is not a build constraint.

//go:build test_dep || !test_dep

package panicwithlogger

// EitherCluster builds with or without test_dep: it is production code.
type EitherCluster struct{ logger *Logger }

func (c *EitherCluster) CreateDatabase(err error) {
	if err != nil {
		panic(err) // want "use the logger instead of panic"
	}
}
