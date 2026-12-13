package main

import "net/http"

func main() { // want "handle termination with signal.NotifyContext in main or run"
	server := &http.Server{}
	_ = server.ListenAndServe()
}
