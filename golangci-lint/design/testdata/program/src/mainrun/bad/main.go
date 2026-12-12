package main

import (
	"context"
	"flag"
)

func main() { // want "main never calls run" "main should call os.Exit or log.Fatal so that a failure gives a non-zero status"
	flag.Parse()       // want `main should only set up the context, call run and exit; move flag.Parse into run`
	helper()()         // want `move helper\(\) into run` `move helper into run`
	_ = len("x")       // want `move len into run`
	_ = context.TODO() // want `move context.TODO into run`
}

func helper() func() { return func() {} }

func run(args []string) int { // want "run should take a context.Context first and return an error or an int exit status"
	return 0
}
