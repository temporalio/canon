package exits

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) { os.Exit(m.Run()) }

func helper() { os.Exit(2) } // want `os.Exit shuts the program down; only func main may do that`
