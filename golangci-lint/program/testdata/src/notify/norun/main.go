package main

import "context"

var _ context.Context

func main() {} // want "handle termination with signal.NotifyContext in main or run"
