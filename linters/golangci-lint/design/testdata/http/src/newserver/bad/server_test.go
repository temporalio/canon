package bad

import "net/http"

func newTestServer() http.Handler {
	logger.Print("test")
	return NewServer()
}
