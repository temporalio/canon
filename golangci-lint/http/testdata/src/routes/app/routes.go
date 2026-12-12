package app

import "net/http"

func addRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/a", func(http.ResponseWriter, *http.Request) {})
	mux.Handle("/b", http.NotFoundHandler())
	http.Handle("/c", http.NotFoundHandler())
}
