//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package style

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFileOrderIgnoresFIFO(t *testing.T) {
	if dir := os.Getenv("CANON_FILE_ORDER_FIFO"); dir != "" {
		require.Equal(t, []string{"helper helper belongs directly after Start"}, orderTestMessages(t, dir, "example.go"))
		return
	}
	dir := t.TempDir()
	writeOrderTestFile(t, dir, "example.go", "package example\nfunc Start() { helper() }\nfunc Pause() {}\nfunc helper() {}\n")
	pipe := filepath.Join(dir, "ignored_test.go")
	require.NoError(t, syscall.Mkfifo(pipe, 0o600))
	require.NoError(t, os.Symlink(pipe, filepath.Join(dir, "ignored_linux.go")))

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestFileOrderIgnoresFIFO$")
	cmd.Env = append(os.Environ(), "CANON_FILE_ORDER_FIFO="+dir)
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
}
