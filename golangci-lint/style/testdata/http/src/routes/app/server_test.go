package app

import "net/http"

func testRoutes(mux *http.ServeMux) {
	mux.Handle("/t", http.NotFoundHandler())
}
