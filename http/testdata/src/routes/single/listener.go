package single

import "net/http"

// listen serves one route, its whole API surface, on a mux of its own.
func listen(h http.Handler) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", h)
	return &http.Server{Handler: mux}
}

// dispatch registers on an unserved mux, which does not count.
func dispatch(h http.Handler) {
	mux := http.NewServeMux()
	mux.Handle("/a", h)
	mux.Handle("/b", h)
}
