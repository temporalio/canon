package custom

import "net/http"

func more(mux *http.ServeMux) {
	mux.Handle("/b", http.NotFoundHandler()) // want "register routes in routing.go"
}
