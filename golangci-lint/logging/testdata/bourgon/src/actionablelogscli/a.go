// Package actionablelogscli implements a command-line tool: its progress
// output is read by the operator who ran it, not a service's log stream.
package actionablelogscli

import (
	"log"

	"github.com/spf13/cobra"
)

func run(_ *cobra.Command) {
	log.Println("starting index mapping update")
	log.Println("done")
}
