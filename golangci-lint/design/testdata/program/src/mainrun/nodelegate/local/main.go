// Command local keeps some of the program in main.
package main

import (
	"example.com/tool"
)

func setup() {}

func main() { // want `define run`
	setup()
	_ = tool.Main()
}
