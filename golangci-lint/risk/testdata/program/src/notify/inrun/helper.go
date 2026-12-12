package main

import (
	"os"
	"os/signal"
)

func subscribe(signals chan<- os.Signal) {
	signal.Notify(signals, os.Interrupt)
}
