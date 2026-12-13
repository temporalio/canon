package exits

import (
	"os"

	"foundation/logger"
)

// init runs before main as part of starting the program.
func init() {
	if os.Getenv("X") == "" {
		os.Exit(1)
	}
}

type U struct{}

func (U) init() { os.Exit(1) } // want `os.Exit shuts the program down; only func main may do that`

// ExampleNotTest is no example: examples are in test files.
func ExampleNotTest() { os.Exit(1) } // want `os.Exit shuts the program down; only func main may do that`

func j() { logger.Fatal("x") } // want `foundation/logger.Fatal shuts the program down; only func main may do that`
