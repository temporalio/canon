package app

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

type state struct{ decoder *json.Decoder }

func use(*json.Decoder) {}

func pair() (int, int) { return 1, 2 }

func complete(w http.ResponseWriter, r *http.Request) {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	_ = dec.Decode(new(int))
	_ = dec.Decode(&struct{}{})
}

func chained(w http.ResponseWriter, r *http.Request) {
	_ = json.NewDecoder(r.Body).Decode(new(int)) // want "assign the request body decoder to a variable and call DisallowUnknownFields on it"
}

func bounded(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, 1)
	dec := json.NewDecoder(body) // want "call DisallowUnknownFields on the request body decoder"
	_ = dec.Decode(new(int))
}

func streaming(w http.ResponseWriter, r *http.Request) {
	var dec = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1))
	dec.DisallowUnknownFields()
	for dec.More() {
		_ = dec.Decode(new(int))
	}
}

func notBody(r *http.Request) {
	_ = json.NewDecoder(strings.NewReader("1")).Decode(new(int))
	var reader io.Reader = strings.NewReader("1")
	_ = json.NewDecoder(reader)
	a, b := pair()
	_, _ = a, b
}

func passed(w http.ResponseWriter, r *http.Request) {
	use(json.NewDecoder(r.Body)) // want "assign the request body decoder to a variable and call DisallowUnknownFields on it"
}

func stored(s *state, r *http.Request) {
	s.decoder = json.NewDecoder(r.Body) // want "assign the request body decoder to a variable and call DisallowUnknownFields on it"
}

func parenthesized(r *http.Request) {
	dec := json.NewDecoder((r.Body)) // want "call DisallowUnknownFields on the request body decoder"
	_ = dec
}
