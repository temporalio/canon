// Command literal keeps some of the program in main.
package main

import (
	"example.com/tool"
)

func main() { // want `define run`
	func() { _ = tool.Main() }()
}
