package app

import "net/http"

func extra(mux *http.ServeMux) {
	mux.Handle("/d", http.NotFoundHandler()) // want "register routes in routes.go"
	http.HandleFunc("/e", nil)               // want "register routes in routes.go"
	_ = http.NewServeMux()
}
