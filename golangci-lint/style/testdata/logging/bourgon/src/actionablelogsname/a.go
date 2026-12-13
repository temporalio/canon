// Package actionablelogsname reads only the program's name from os.Args,
// as a service does to name itself: it is not a command-line tool.
package actionablelogsname

import (
	"log"
	"os"
)

func run(index int) string {
	log.Println("starting", os.Args[0]) // want "only marks progress; log what someone must act on, or log it at debug level"
	return []string{"a"}[index]
}

type holder struct{ items []string }

func pick(h holder) string { return h.items[0] }
