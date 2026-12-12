package actionablelogs

import (
	"fmt"
	"log"
	"log/slog"

	"go.uber.org/zap"
)

type Logger interface{ Info(msg string) }

type other struct{}

func (other) Info(msg string) {}

func f(logger *zap.Logger, iface Logger, o other, e error) {
	log.Println("starting server") // want `log message "starting server" only marks progress; log what someone must act on`
	log.Printf("Entering %s", "x") // want `log message "Entering %s" only marks progress`
	slog.Info("cache miss rate high")
	logger.Info("done.") // want `log message "done." only marks progress`
	iface.Info("here")   // want `log message "here" only marks progress`
	o.Info("here")
	logger.Debug("starting dial") // debug logging is Bourgon's exception, for problem diagnosis
	slog.Debug("entering handler")
	logger.Warn("starting over") // want `log message "starting over" only marks progress`
	logger.Warn("start failed, rolling back")
	logger.Info("exiting with failure after 3 attempts")
	logger.Info("Finish deleting executions with some errors.")
	logger.Info("Start New Execution failed. Error")
	logger.Info("starting; failover pending") // want `log message "starting; failover pending" only marks progress`
	log.Println()
	msg := "start"
	log.Println(msg)
	log.Println(42)
	log.Print("!!!")
	fmt.Println("starting")
	_ = logger.Sync()
	_ = e.Error()
	fn := func() {}
	fn()
	_ = len("x")
}
