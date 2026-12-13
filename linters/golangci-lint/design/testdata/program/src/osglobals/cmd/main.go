package main

import "os"

type tool struct{}

func (tool) main() {
	_ = os.Args // want "only main may use os.Args"
}

func helper() string {
	return os.Getenv("X") // want "only main may use os.Getenv"
}

func main() {
	_ = os.Args
	_ = os.Getenv("X")
	_, _, _ = os.Stdin, os.Stdout, os.Stderr
}
