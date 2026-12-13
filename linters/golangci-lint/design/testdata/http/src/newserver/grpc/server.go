package grpc

import "net/http"

var defaultModule = []string{"history", "matching"}

// Server runs RPC services; it has nothing to do with net/http.
type Server interface{ Start() error }

type server struct{ modules []string }

func (server) Start() error { return nil }

// NewServer builds an RPC server, not an HTTP service.
func NewServer(extra ...string) (Server, error) {
	return server{modules: append(defaultModule, extra...)}, nil
}

func metricsHandler() http.Handler { return http.NotFoundHandler() }
