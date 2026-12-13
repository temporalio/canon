package app

import "net/http"

func servers() {
	_ = http.Server{} // want "http.Server should set ReadTimeout, ReadHeaderTimeout, WriteTimeout, IdleTimeout"
	_ = http.Server{} //nolint:gosec // behind a proxy that times out
}
