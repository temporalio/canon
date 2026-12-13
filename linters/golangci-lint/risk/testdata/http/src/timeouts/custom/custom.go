package custom

import (
	"net/http"
	"time"
)

var (
	_ = http.Server{ReadTimeout: time.Second}
	_ = http.Server{WriteTimeout: time.Second} // want "http.Server should set ReadTimeout"
)
