package app

import (
	"net/http"
	"net/url"
	"time"
)

func fetch(header http.Header) {
	_, _ = http.Get("u")                    // want "http.Get uses the default client, which has no timeout; use an http.Client with a Timeout"
	_, _ = http.Head("u")                   // want "http.Head uses the default client"
	_, _ = http.Post("u", "t", nil)         // want "http.Post uses the default client"
	_, _ = http.PostForm("u", url.Values{}) // want "http.PostForm uses the default client"
	_ = http.DefaultClient                  // want "http.DefaultClient uses the default client"
	_ = &http.Client{Timeout: time.Second}
	_ = http.Client{}    // want "http.Client should set Timeout"
	_ = new(http.Client) // want "build the http.Client with a composite literal that sets Timeout"
	_ = http.Client{nil, nil, nil, time.Second}
	_ = header.Get("k")
}
