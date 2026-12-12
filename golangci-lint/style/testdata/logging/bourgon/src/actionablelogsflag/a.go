// Package actionablelogsflag implements a command-line tool that parses
// its flags.
package actionablelogsflag

import (
	"flag"
	"log"
)

// Main runs the tool.
func Main() {
	flag.Parse()
	log.Println("starting")
}
