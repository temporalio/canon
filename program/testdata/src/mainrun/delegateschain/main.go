// Command delegateschain runs the application example.com/tool builds.
package main

import (
	"os"

	"example.com/tool"
)

func main() {
	if err := tool.NewApp().Run(os.Args[:1]); err != nil {
		os.Exit(1)
	}
}
