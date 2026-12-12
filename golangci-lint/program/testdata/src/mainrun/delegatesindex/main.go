// Command delegatesindex hands the program its first argument.
package main

import (
	"os"

	"example.com/tool"
)

func main() {
	tool.Generate((os.Args[0]))
}
