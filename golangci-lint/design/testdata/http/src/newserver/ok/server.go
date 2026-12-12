package ok

import (
	"log"
	"net/http"
)

func NewServer(logger *log.Logger) http.Handler {
	mux := http.NewServeMux()
	logger.Print("ready")
	return mux
}
