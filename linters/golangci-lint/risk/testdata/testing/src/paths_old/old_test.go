//go:build go1.25

package paths_old

import "os"

func write() {
	_ = os.WriteFile("/tmp/out", nil, 0o644) // want `hardcoded path "/tmp/out"; use t.TempDir\(\)$`
}
