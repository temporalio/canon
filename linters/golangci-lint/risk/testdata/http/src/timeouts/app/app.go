package app

import (
	"net/http"
	"time"
)

func servers() {
	_ = &http.Server{
		ReadTimeout:       time.Second,
		ReadHeaderTimeout: time.Second,
		WriteTimeout:      time.Second,
		IdleTimeout:       time.Second,
	}
	_ = http.Server{Addr: ":80", ReadTimeout: time.Second} // want "http.Server should set ReadHeaderTimeout, WriteTimeout, IdleTimeout"
	_ = new(http.Server)                                   // want "build the http.Server with a composite literal that sets ReadTimeout, ReadHeaderTimeout, WriteTimeout, IdleTimeout"
	_ = new(int)
	_ = http.Server{} // want "http.Server should set ReadTimeout, ReadHeaderTimeout, WriteTimeout, IdleTimeout"
	_ = []int{1}
	_ = map[string]int{"a": 1}
	_ = len("x")
	_ = (func() int)(nil)
	f := func() int { return 0 }
	_ = f()
}
