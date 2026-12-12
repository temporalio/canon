package exitslog

import "customlog"

func a() { customlog.Fatal("x") } // want `customlog.Fatal shuts the program down; only func main may do that`

func b(entry customlog.Entry) { entry.Fatal("x") }
