// Command std keeps some of the program in main.
package main

import (
	"os"
	"strings"

	"example.com/tool"
)

func main() { // want `define run`
	_ = tool.RunTool(strings.Fields(os.Args[0]))
}
