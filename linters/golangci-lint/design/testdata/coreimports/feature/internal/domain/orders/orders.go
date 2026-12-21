package orders

import (
	"math/rand"
	"net/url"
	"os"
	clock "time"

	_ "example.org/project/dep"
	_ "example.org/project/feature/internal/domain/values"
	_ "example.org/project/shell" // want `core package example.org/project/feature/internal/domain/orders imports example.org/project/shell, which is outside the core; move the logic into the core or pass it in through an interface \(core_imports\)`
)

var (
	_ = clock.Now()     // want `calls time\.Now; pass the value in or inject the dependency \(core_imports\)`
	_ = os.LookupEnv    // References alone do not call the function.
	_ = os.Getenv("X")  // want "calls os.Getenv"
	_ = rand.Intn(10)   // want "calls math/rand.Intn"
	_ = url.URL{}
	_ = clock.Unix(0, 0)
	_ = rand.New(rand.NewSource(1)).Intn(10)
)
