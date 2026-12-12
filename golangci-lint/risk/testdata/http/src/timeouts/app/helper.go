package app

import (
	"net/http"
	"testing"
)

// Test helpers serve only tests on loopback listeners: there are no slow or
// malicious clients for the timeouts to defend against.

func NewTestServer(t *testing.T, handler http.Handler) *http.Server {
	t.Helper()
	return &http.Server{Handler: handler}
}

func benchServer(b *testing.B) *http.Server {
	start := func() *http.Server { return new(http.Server) }
	_ = b
	return start()
}

func fuzzServer(f *testing.F) http.Server { _ = f; return http.Server{} }

func anyTest(tb testing.TB) http.Server { _ = tb; return http.Server{} }

func later() func(*testing.T) *http.Server {
	return func(t *testing.T) *http.Server { _ = t; return &http.Server{} }
}

func withName(name string, handler http.Handler) *http.Server {
	return &http.Server{Addr: name, Handler: handler} // want "http.Server should set ReadTimeout, ReadHeaderTimeout, WriteTimeout, IdleTimeout"
}

func byValue(t testing.T) http.Server { _ = t; return http.Server{} } // want "http.Server should set ReadTimeout, ReadHeaderTimeout, WriteTimeout, IdleTimeout"

func testClient(t *testing.T) *http.Client {
	_ = t
	return &http.Client{} // client timeouts are a different rule
}

var packageServer = &http.Server{} // want "http.Server should set ReadTimeout, ReadHeaderTimeout, WriteTimeout, IdleTimeout"
