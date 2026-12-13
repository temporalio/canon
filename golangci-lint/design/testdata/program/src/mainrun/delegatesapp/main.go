// Command delegatesapp hands the whole program to an application that
// example.com/tool builds.
package main

import (
	"os"

	"example.com/tool"
)

func main() {
	app := tool.NewApp()
	if err := app.Run(os.Args); err != nil {
		os.Exit(1)
	}
}
