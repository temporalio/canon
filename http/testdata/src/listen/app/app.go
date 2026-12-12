package app

import "net/http"

func serve(srv *http.Server) error {
	_ = http.ListenAndServe(":80", nil)               // want "http.ListenAndServe runs a server with no timeouts; configure an http.Server and call its method"
	_ = http.ListenAndServeTLS(":443", "c", "k", nil) // want "http.ListenAndServeTLS runs a server with no timeouts"
	start := http.ListenAndServe                      // want "http.ListenAndServe runs"
	_ = start
	return srv.ListenAndServe()
}
