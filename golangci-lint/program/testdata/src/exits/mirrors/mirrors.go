// Package mirrors exits outside main, under revive's deep-exit, which
// only-main-exits mirrors.
package mirrors

import "os"

// nolint:revive
func covered() {
	os.Exit(1)
}

//revive:disable:deep-exit
func disabled() { os.Exit(2) }

//revive:enable:deep-exit

//nolint:gocritic // not the mirrored linter
func uncovered() {
	os.Exit(3) // want `os.Exit shuts the program down; only func main may do that`
}
