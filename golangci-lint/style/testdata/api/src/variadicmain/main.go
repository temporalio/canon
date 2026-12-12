package main

// Package main cannot be imported, so every call of Run is here.
func Run(args []string) {} // want "every call of Run passes a slice literal"

func main() {
	Run([]string{"run"})
}
