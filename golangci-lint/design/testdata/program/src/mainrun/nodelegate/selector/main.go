// Command selector passes main's own choice of file.
package main

import (
	"os"

	"example.com/tool"
)

func main() { // want `define run`
	tool.Generate(os.DevNull)
}
