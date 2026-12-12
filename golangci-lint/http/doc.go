// Package http holds analyzers for HTTP servers, clients, and handlers.
//
// Analyzers
//
//   - client_timeout: no http.Get, http.Post or http.DefaultClient; use a client with a timeout
//   - disallow_unknown_fields: JSON decoders of request bodies call DisallowUnknownFields()
//   - json_helpers: JSON is encoded and decoded through shared generic helpers, not inline in each handler
//   - middleware_shape: middleware is func(http.Handler) http.Handler; its dependencies go to an outer function that returns it
//   - new_server: NewServer takes every dependency as an argument and returns an http.Handler
//   - no_default_mux: no http.Handle or http.HandleFunc on DefaultServeMux; use your own mux
//   - no_global_dependencies: dependencies live on an application struct, injected rather than global
//   - no_listen_and_serve: no http.ListenAndServe or http.ListenAndServeTLS package functions
//   - routes_file: all routes are registered in one routes.go file
//   - server_error_helper: server errors go through one central helper that logs details and hides them from the client
//   - server_timeouts: every http.Server sets ReadTimeout, ReadHeaderTimeout, WriteTimeout and IdleTimeout
//   - trailing_json: after decoding, check for trailing data (a second Decode returns io.EOF)
//   - valid_method: a Valid method is Valid(ctx) map[string]string, and request types decoded from JSON have one
package http
