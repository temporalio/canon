// Command delegates hands the whole program to example.com/tool.
package main

import (
	"fmt"
	"os"

	"example.com/tool"
)

func main() {
	if err := tool.RunTool(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
