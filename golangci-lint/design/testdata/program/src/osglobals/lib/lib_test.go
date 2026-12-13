package lib

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) { os.Exit(m.Run()) }

func TestGate(t *testing.T) {
	if os.Getenv("RUN_SLOW") != "1" {
		t.Skip("set RUN_SLOW=1")
	}
}

func Test(t *testing.T) { _ = os.Args }

func BenchmarkRead(b *testing.B) { _ = os.Getenv("N") }

func FuzzRead(f *testing.F) { _ = os.Stdin }

func ExampleShow() { show() }

func Testify(t *testing.T) { _ = os.Getenv("X") } // want "only main may use os.Getenv"

func helper() string { return os.Getenv("X") } // want "only main may use os.Getenv"

type suite struct{}

func (suite) TestMethod() { _ = os.Getenv("X") } // want "only main may use os.Getenv"
