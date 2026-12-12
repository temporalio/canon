package lib

import (
	"os"
	"os/signal"
)

func listen(signals chan os.Signal) {
	signal.Notify(signals)
}

func main() {}
