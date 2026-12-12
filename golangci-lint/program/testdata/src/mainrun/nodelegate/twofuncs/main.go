// Command twofuncs keeps some of the program in main.
package main

import (
	"example.com/tool"
)

func main() { // want `define run`
	tool.Setup()
	_ = tool.Main()
}
