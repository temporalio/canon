// Package tool is a program that a main package can hand itself over to.
package tool

// RunTool runs the program with the command line.
func RunTool(args []string) error { return nil }

// Main runs the program.
func Main() error { return nil }

// App is a command-line application.
type App struct{}

// NewApp builds the application.
func NewApp() *App { return &App{} }

// Run runs the application with the command line.
func (a *App) Run(args []string) error { return nil }

// Generate writes code for data.
func Generate(data string) {}

// Setup prepares the program.
func Setup() {}
