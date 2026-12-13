package app

import . "net/http"

func dot() {
	Handle("/x", NotFoundHandler()) // want "register routes in routes.go"
}
