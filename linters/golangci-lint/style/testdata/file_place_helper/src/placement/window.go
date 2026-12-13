//go:build go1.27

package placement

func OpenWindow() { buildSpecific() }

func scheduled() {} // want "function scheduled.*schedule.go"
