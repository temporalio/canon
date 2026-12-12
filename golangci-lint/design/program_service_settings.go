package design

import (
	"github.com/temporalio/lintx/internal/entrypoint"
)

// The rule IDs.
const mainCallsRunID = "main-calls-run"

const noOSGlobalsID = "no-os-globals"

const programTestThroughRunID = "test-through-run"

const osPath = "os"

const fmtPath = "fmt"

const logPath = "log"

// mainCallsRunDoc details what main-calls-run flags.
const mainCallsRunDoc = "In package main, flags a missing run function (named by the analyzer's \"function\" flag; the " +
	"analyzers of " + entrypoint.NotifyContextID + " and " + programTestThroughRunID + " each have a \"function\" flag of their own, " +
	"so a program that names it differently sets all three), a run whose first " +
	"parameter is not a context.Context or whose single result is not an error or an int exit status, " +
	"any call in main other than run, os.Exit, log.Fatal/Fatalf/Fatalln, signal.NotifyContext, " +
	"context.Background, fmt.Fprint/Fprintf/Fprintln and calls of local function values such as stop or cancel " +
	"(a conversion such as int(code) is not a call), and a main that never calls run or never calls os.Exit or " +
	"log.Fatal/Fatalf/Fatalln, which print and exit with status 1. A missing run is not flagged when main hands the " +
	"whole program to another package: main has no function literal and no loop, switch, select, go or defer " +
	"statement, and of its calls besides those above exactly one is a package-level function and the rest are " +
	"methods, all declared outside the standard library and package main and passed nothing but os.Args or an " +
	"index or slice of it. Ryer's run exists so that \"test code can call run to execute your program\"; test " +
	"code can already call that function, and a run in main would only forward to it."
