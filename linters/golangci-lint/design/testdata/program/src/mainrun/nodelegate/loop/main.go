// Command loop keeps some of the program in main.
package main

import (
	"example.com/tool"
)

func main() { // want `define run`
	for range 2 {
		_ = tool.Main()
	}
}
