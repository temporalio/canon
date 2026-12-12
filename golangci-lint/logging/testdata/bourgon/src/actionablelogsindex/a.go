// Package actionablelogsindex reads the argument a variable indexes.
package actionablelogsindex

import (
	"log"
	"os"
)

func run(index int) {
	log.Println("starting", (os.Args)[index])
}
