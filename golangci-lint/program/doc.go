// Package program holds analyzers for program entry points and exit behavior.
//
// The only_main_exits rule exempts logger Fatal methods.
//
// Analyzers
//
//   - main_calls_run: main only calls run(ctx, args, getenv, stdin, stdout, stderr) and exits non-zero on error
//   - no_os_globals: outside main, don't touch os.Args, os.Getenv, os.Stdin, os.Stdout or os.Stderr; use the injected values
//   - only_main_exits: only func main shuts the program down
//   - signal_notify_context: handle termination with signal.NotifyContext in run
package program
