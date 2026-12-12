//go:build go1.26

package paths

import (
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"path"
	"path/filepath"
)

const (
	root   = "/tmp"
	stored = "/tmp/data.txt"
	near   = "/tmpfoo"
	rel    = "relative/tmp"
)

type config struct{ SchemaDir string }

func temporary(name string) {
	_ = os.TempDir()                // want `os.TempDir in a test; use t.TempDir\(\)`
	_, _ = os.MkdirTemp("", "x")    // want `os.MkdirTemp in a test; use t.TempDir\(\)`
	_, _ = os.CreateTemp("", "x")   // want `os.CreateTemp in a test; use t.TempDir\(\)`
	_, _ = ioutil.TempDir("", "x")  // want `io/ioutil.TempDir in a test; use t.TempDir\(\)`
	_, _ = ioutil.TempFile("", "x") // want `io/ioutil.TempFile in a test; use t.TempDir\(\)`
	_, _ = os.Getwd()

	_ = os.MkdirAll(root, 0o755)                          // want `hardcoded path "/tmp"; use t.TempDir\(\), or t.ArtifactDir\(\) for output kept after the test`
	_ = os.WriteFile("/tmp/data.txt", nil, 0o644)         // want `hardcoded path "/tmp/data.txt"`
	_, _ = ioutil.ReadFile("/var/tmp/x")                  // want `hardcoded path "/var/tmp/x"`
	_, _ = filepath.Glob(filepath.Join("/var/tmp", name)) // want `hardcoded path "/var/tmp"`
	_ = os.Remove(path.Join("/tmp/a", name))              // want `hardcoded path "/tmp/a"`
	_, _ = net.Dial("unix", "/tmp/sock")                  // want `hardcoded path "/tmp/sock"`
	_ = os.Remove(near)
	_ = os.Remove(rel)

	dir := "/tmp/xdc"                            // want `hardcoded path "/tmp/xdc"`
	file := fmt.Sprintf("/tmp/xdc/%s.log", name) // want `hardcoded path "/tmp/xdc/%s.log"`
	_ = os.MkdirAll(dir, 0o755)
	_, _ = os.Create(file)
	_ = os.Remove("/tmp/" + name) // want `hardcoded path "/tmp/"`
	_ = os.Remove(name + "/tmp")
}

func stores() {
	_ = config{SchemaDir: stored}
	_ = config{SchemaDir: "/tmp"}
	_ = &net.UnixAddr{Name: "/tmp/socket"}
	_ = fmt.Sprintf("/tmp/%s", "x")
	_ = os.Getenv("/tmp/x")
	_, _ = fmt.Println("/tmp/printed")
	var f *os.File
	_, _ = f.WriteString("/tmp/content")
}
