package ports

import (
	"context"
	"net"
	"net/http"
)

const (
	bound    = "localhost:8080"
	stored   = "localhost:8081"
	callback = "http://localhost:9999/callback"
	remote   = "cluster-b:7233"
	free     = "localhost:0"
)

type config struct{ Endpoint string }

func listen(ctx context.Context) {
	_, _ = net.Listen("tcp", ":9090")              // want `hardcoded port in ":9090"`
	_, _ = net.Listen("tcp", "[::1]:443")          // want `hardcoded port in "\[::1\]:443"`
	_, _ = net.ListenPacket("udp", "0.0.0.0:8125") // want `hardcoded port in "0.0.0.0:8125"`
	_, _ = net.Listen("tcp", bound)                // want `hardcoded port in "localhost:8080"`
	_, _ = net.Listen("tcp", free)
	_, _ = net.Listen("tcp", "localhost:0")
	_, _ = net.Listen("tcp", remote)
	_, _ = net.Listen("tcp", "db.example.com:5432")
	var lc net.ListenConfig
	_, _ = lc.Listen(ctx, "tcp", ("127.0.0.1:7233"))           // want `hardcoded port in "127.0.0.1:7233"`
	_, _ = lc.ListenPacket(ctx, "udp", "[::]:7233")            // want `hardcoded port in "\[::\]:7233"`
	_ = http.ListenAndServe("localhost:8082", nil)             // want `hardcoded port in "localhost:8082"`
	_ = http.ListenAndServeTLS(":8443", "cert", "key", nil)    // want `hardcoded port in ":8443"`
	_ = http.ListenAndServe("http://127.0.0.1:8083/path", nil) // want `hardcoded port in "http://127.0.0.1:8083/path"`

	address := "localhost:8084" // want `hardcoded port in "localhost:8084"`
	if ctx != nil {
		address = ":8085" // want `hardcoded port in ":8085"`
	}
	copied := address
	_, _ = net.Listen("tcp", copied)

	server := &http.Server{Addr: "localhost:8086"} // want `hardcoded port in "localhost:8086"`
	other := http.Server{Handler: nil, Addr: free}
	_, _ = server, other
}

func stores() {
	_ = config{Endpoint: stored}
	_ = config{Endpoint: "localhost:8087"}
	_ = []string{callback, "127.0.0.1:1234", "http://localhost:9999/first"}
	_, _ = net.Dial("tcp", "localhost:5432")
	_ = struct{ Addr string }{Addr: "localhost:8088"}
	_, _ = net.Listen("tcp", ratio)
	a, b := "localhost:8089", 1
	_, _ = a, b
	x, y := pair()
	_, _ = x, y
	_, _ = net.Listen("tcp", "localhost"+suffix())
	listenVar := net.Listen
	_, _ = listenVar("tcp", "localhost:8090")
	_ = len("localhost:8091")
	var err error
	_ = err.Error()
}

const ratio = "ratio 1:2"

func pair() (string, string) { return "", "" }

func suffix() string { return ":1" }
