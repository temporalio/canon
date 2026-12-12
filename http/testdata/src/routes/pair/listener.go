package pair

import "net/http"

// listen serves two routes outside routes.go.
func listen(h http.Handler) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", h) // want "register routes in routes.go"
	mux.Handle("/health", h)  // want "register routes in routes.go"
	return &http.Server{Handler: mux}
}
