package app

import "net/http"

func routes(mux *http.ServeMux) {
	http.Handle("/", http.NotFoundHandler())                               // want "http.Handle uses DefaultServeMux; create your own http.ServeMux"
	http.HandleFunc("/f", func(w http.ResponseWriter, r *http.Request) {}) // want "http.HandleFunc uses DefaultServeMux"
	_ = http.DefaultServeMux                                               // want "http.DefaultServeMux uses DefaultServeMux"
	mux.Handle("/", http.NotFoundHandler())
}
