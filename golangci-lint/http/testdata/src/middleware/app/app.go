package app

import (
	"log"
	"net/http"
)

func logging(h http.Handler) http.Handler { return h }

func auth(logger *log.Logger, h http.Handler) http.Handler { return h } // want "middleware should be func\\(http.Handler\\) http.Handler"

func wrap(h http.HandlerFunc) http.HandlerFunc { return h } // want "middleware should be"

func fallible(h http.Handler) (http.Handler, error) { return h, nil } // want "middleware should be"

func toFunc(h http.Handler) http.HandlerFunc { return h.ServeHTTP } // want "middleware should be"

func fromFunc(h http.HandlerFunc) http.Handler { return h } // want "middleware should be"

func newMiddleware(logger *log.Logger) func(http.Handler) http.Handler { return logging }

func maker(n int) http.Handler { return nil }

func consumer(h http.Handler) int { return 0 }

var unrelated = 1
