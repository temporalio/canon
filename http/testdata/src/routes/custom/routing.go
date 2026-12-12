package custom

import "net/http"

func addRoutes(mux *http.ServeMux) {
	mux.Handle("/a", http.NotFoundHandler())
}
