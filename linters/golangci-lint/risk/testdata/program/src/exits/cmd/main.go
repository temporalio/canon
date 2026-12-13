package main

import (
	"log"
	"os"
)

func main() {
	func() { log.Fatal("x") }()
	os.Exit(1)
}

func other() { os.Exit(1) } // want `os.Exit shuts the program down; only func main may do that`
