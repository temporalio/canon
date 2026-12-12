// Package actionablelogsargs implements a command-line tool that reads its
// arguments itself: its progress output is read by whoever ran it.
package actionablelogsargs

import (
	"log"
	"os"
)

// Main runs the command os.Args names.
func Main() {
	if len(os.Args) < 2 {
		log.Fatalf("expected a command")
	}
	log.Printf("starting %s", os.Args[1])
}
