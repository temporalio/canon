package app

import (
	"net/http"
	"testing"
)

func testClient(t *testing.T) *http.Client {
	_ = t
	return &http.Client{} // want "http.Client should set Timeout"
}
