// Command delegatesconversion hands the program to another package; the
// conversion beside it calls nothing.
package main

import (
	"os"

	"example.com/tool"
)

func main() {
	_ = tool.RunTool(os.Args)
	_ = []string(os.Args)
}
