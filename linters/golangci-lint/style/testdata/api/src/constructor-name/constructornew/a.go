package constructornew

type Cache struct{}

// New makes a type not named after the package.
func New() *Cache { return nil } // want "New returns Cache; name it NewCache"

// Other is a second exported type: New does not say which it makes.
type Other struct{}
