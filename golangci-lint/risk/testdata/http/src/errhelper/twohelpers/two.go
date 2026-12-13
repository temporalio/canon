package twohelpers

import (
	"log"
	"net/http"
)

// Two functions shaped like the helper: neither is the one central helper.

func serverError(w http.ResponseWriter, err error) {
	log.Print(err)
	w.WriteHeader(http.StatusInternalServerError) // want "server errors are written from 2 functions"
}

func internalError(r *http.Request, w http.ResponseWriter, err error) {
	log.Print(r.URL, err)
	w.WriteHeader(http.StatusInternalServerError) // want "server errors are written from 2 functions"
}

// writeOnly takes a writer but no error, and logError an error but no
// writer: neither is shaped like the helper.
func writeOnly(w http.ResponseWriter, code int) { w.WriteHeader(code) }

func logError(err error) { log.Print(err) }
