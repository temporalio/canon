package paths

import (
	"os"
	"testing"
)

func TestPaths(t *testing.T) {
	_ = os.WriteFile("/tmp/out", nil, 0o644)   // want `hardcoded path "/tmp/out"`
	_ = os.WriteFile("/tmp/quiet", nil, 0o644) //nolint:usetesting // the command under test reads it there
}
