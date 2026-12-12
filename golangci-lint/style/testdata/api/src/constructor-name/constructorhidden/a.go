package constructorhidden

// state is not exported: the package exports no type for New to be named
// after.
type state struct{}

func New() *state { return nil } // want "New returns state; name it NewState"
