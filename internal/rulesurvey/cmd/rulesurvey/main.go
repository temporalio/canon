package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/temporalio/canon/internal/rulesurvey"
)

func main() {
	if err := rulesurvey.Run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
