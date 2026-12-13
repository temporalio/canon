// Command data keeps some of the program in main.
package main

import (
	"example.com/tool"
)

// data is program logic that lives in package main.
const data = "settings"

func main() { // want `define run`
	tool.Generate(data)
}
