// Package exits stops the program outside main.
package exits

import "os"

func kept() {
	os.Exit(1) // want `os.Exit shuts the program down; only func main may do that`
}

func suppressed() {
	os.Exit(2) //nolint:revive // the process is a test helper
}
