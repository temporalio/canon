package exits

import "os"

func Example() { os.Exit(0) }

func ExampleU_method() { os.Exit(0) }

func Example_suffix() { os.Exit(0) }

func Examplelower() { os.Exit(1) } // want `os.Exit shuts the program down; only func main may do that`

func ExampleArgs(code int) { os.Exit(code) } // want `os.Exit shuts the program down; only func main may do that`
