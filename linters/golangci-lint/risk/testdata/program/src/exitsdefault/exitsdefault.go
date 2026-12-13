package exitsdefault

import "customlog"

// a is not flagged: customlog is no logging package by default.
func a() { customlog.Fatal("x") }
