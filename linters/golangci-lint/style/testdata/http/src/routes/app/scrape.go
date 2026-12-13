package app

import (
	"net/http"
	"net/http/httptest"
)

// scrape dispatches one request in process; nothing serves its mux.
func scrape(h http.Handler) int {
	mux := http.NewServeMux()
	mux.Handle("/metrics", h)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	return recorder.Code
}

// serve hands its mux to a server, so the mux is a served route table.
func serve(h http.Handler) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", h) // want "register routes in routes.go"
	return &http.Server{Handler: mux}
}

// reassigned is later replaced, so it is not a plain local mux.
func reassigned(h http.Handler) {
	mux := http.NewServeMux()
	mux.Handle("/a", h) // want "register routes in routes.go"
	mux = nil
	other, n := http.NewServeMux(), 1
	other.Handle("/b", h) // want "register routes in routes.go"
	_ = n
	var plain *http.ServeMux
	plain = new(http.ServeMux)
	plain.Handle("/c", h) // want "register routes in routes.go"
	holder := struct{ mux *http.ServeMux }{}
	holder.mux = http.NewServeMux()
	holder.mux.Handle("/d", h) // want "register routes in routes.go"
	count := len("x")
	_ = count
}
