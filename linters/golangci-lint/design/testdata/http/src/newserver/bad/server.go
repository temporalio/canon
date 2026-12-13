package bad

import (
	"log"
	"net/http"
)

var logger = log.Default()

const greeting = "hello"

type server struct{}

func NewServer() *http.ServeMux { // want "NewServer should return an http.Handler"
	mux := http.NewServeMux()
	logger.Print(greeting) // want "NewServer should take logger as an argument instead of reading a package-level variable"
	logger.Print(greeting)
	return mux
}

func (server) NewServer() *http.ServeMux { return nil }

func helper() {}
