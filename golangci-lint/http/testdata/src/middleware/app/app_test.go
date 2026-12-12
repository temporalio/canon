package app

import "net/http"

func testMiddleware(n int, h http.Handler) http.Handler { return h }
