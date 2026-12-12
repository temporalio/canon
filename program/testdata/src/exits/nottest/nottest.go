package nottest

import "os"

func TestMain() { os.Exit(0) } // want `os.Exit shuts the program down; only func main may do that`
