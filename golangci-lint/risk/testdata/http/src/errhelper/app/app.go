package app

import (
	"fmt"
	"log"
	"net/http"
)

var limit = 1

func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func other(w http.ResponseWriter) {
	w.WriteHeader(500) // want "server errors are written from 3 functions; send them through one helper that logs the details"
	w.WriteHeader(http.StatusOK)
}

func leaky(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), http.StatusBadRequest)                  // want "do not send error details to the client; log them in the server error helper"
	http.Error(w, fmt.Sprintf("failed: %v", err), http.StatusNotFound) // want "do not send error details"
	http.Error(w, "bad request", http.StatusBadRequest)
	http.Error(w, "bad", limit)
	w.Header()
}

type handler struct{ w http.ResponseWriter }

// fromField takes an error but writes through a field, not a parameter.
func fromField(h *handler, err error) {
	log.Print(err)
	h.w.WriteHeader(http.StatusInternalServerError) // want "server errors are written from 3 functions"
}

func tupleError(args func() (http.ResponseWriter, string, int)) {
	http.Error(args())
}
