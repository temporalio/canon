package constructoronly

// Assertions is the only type the package exports: New makes it, as ring.New
// makes a ring.Ring.
type Assertions struct{ t helper }

type helper interface{ Helper() }

// Exported functions and values are not types.
const Version = 1

func Equal() bool { return true }

func New() Assertions { return Assertions{} }
