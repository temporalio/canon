package app

import (
	"net/http"
	"time"
)

// Chain applies middleware; it is not middleware itself.
func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for _, mw := range mws {
		h = mw(h)
	}
	return h
}

type middleware func(http.Handler) http.Handler

func chain(h http.Handler, mws []middleware) http.Handler { return h }

func applyOne(mw func(http.HandlerFunc) http.HandlerFunc, h http.HandlerFunc) http.HandlerFunc {
	return mw(h)
}

// NewHandler is an exported wrapper with options, as instrumentation
// libraries and the standard library's http.TimeoutHandler provide.
func NewHandler(h http.Handler, operation string, timeout time.Duration) http.Handler { return h }

type instrumenter struct{}

// Instrument is an exported method wrapping a handler.
func (instrumenter) Instrument(h http.Handler, name string) http.Handler { return h }

func (instrumenter) withName(h http.Handler, name string) http.Handler { return h } // want "middleware should be"

func withPrefix(prefix string, h http.Handler) http.Handler { return h } // want "middleware should be"

func handlerFactory(f func(http.ResponseWriter, *http.Request), h http.Handler) http.Handler { // want "middleware should be"
	return h
}
