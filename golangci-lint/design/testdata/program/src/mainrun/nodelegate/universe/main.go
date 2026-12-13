// Command universe keeps some of the program in main.
package main

import (
	"example.com/tool"
)

var failure error

func main() { // want `define run`
	_ = tool.Main()
	_ = failure.Error()
}
