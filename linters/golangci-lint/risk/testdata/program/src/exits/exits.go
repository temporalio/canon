package exits

import (
	"fmt"
	"log"
	"os"
	"syscall"
)

type Logger struct{}

func (Logger) Fatalf(string, ...any) {}

func (Logger) Info() {}

func a() { os.Exit(1) } // want `os.Exit shuts the program down; only func main may do that`

func b() { log.Fatal("x") } // want `log.Fatal shuts the program down; only func main may do that`

func logVariants() {
	log.Fatalf("%s", "x") // want `log.Fatalf shuts the program down; only func main may do that`
	log.Fatalln("x")      // want `log.Fatalln shuts the program down; only func main may do that`
}

func c(l Logger) { l.Fatalf("x") }

func d() { syscall.Exit(1) } // want `syscall.Exit shuts the program down; only func main may do that`

func e(l *log.Logger) { l.Fatalln() }

func main() { os.Exit(0) } // want `os.Exit shuts the program down; only func main may do that`

func f() {
	_ = os.Getenv("x")
	fmt.Println()
}

func g() {
	exit := os.Exit
	exit(1)
}

type T struct{}

func (T) main() { os.Exit(1) } // want `os.Exit shuts the program down; only func main may do that`

func h() {
	l := Logger{}
	l.Info()
	l.Fatalf("x")
}

var _ = fmt.Sprint(1)

// FatalError only builds an error: a Fatal function of no logging package
// and no logger type does not end the program.
func FatalError(message string) error { return fmt.Errorf("%s", message) }

func i() error { return FatalError("x") }

type LoggerWrapper struct{ logger *log.Logger }

func (w LoggerWrapper) Fatalf(format string, args ...any) {
	w.logger.Fatalf(format, args...)
}

func (LoggerWrapper) Fatalln(logger *log.Logger, args ...any) {
	logger.Fatalln(args...)
}

func (LoggerWrapper) Fatal() {
	log.Fatal("x") // want "log.Fatal shuts the program down"
}

func (w LoggerWrapper) FatalWithSideEffect() {
	fmt.Println("exiting")
	w.logger.Fatal("x")
}

func serveWithLogger(w LoggerWrapper) {
	w.Fatalf("startup")
}

type Service struct{ log *log.Logger }

func (s Service) FatalStartup() {
	s.log.Fatal("startup")
}

func serve(s Service) { s.FatalStartup() }
