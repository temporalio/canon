package app

import (
	"encoding/json"
	"net/http"
)

func encode[T any](w http.ResponseWriter, r *http.Request, status int, v T) error {
	return json.NewEncoder(w).Encode(v)
}

func decode[T any](r *http.Request) (T, error) {
	var v T
	err := json.NewDecoder(r.Body).Decode(&v)
	return v, err
}

func index(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(1)      // want "encode and decode JSON through shared helpers instead of calling json.NewEncoder in a handler"
	data, _ := json.Marshal(1)            // want "calling json.Marshal in a handler"
	_, _ = json.MarshalIndent(1, "", " ") // want "calling json.MarshalIndent in a handler"
	_ = json.Unmarshal(data, new(int))    // want "calling json.Unmarshal in a handler"
	nested := func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(new(int)) // want "calling json.NewDecoder in a handler"
	}
	_ = nested
	_ = encode(w, r, 1, 1)
}

func handleThing() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(1) // want "calling json.NewEncoder in a handler"
	})
}

func assembly(w http.ResponseWriter, r *http.Request)

// decodeOrFail is a helper with results, not a handler.
func decodeOrFail(w http.ResponseWriter, r *http.Request) (int, bool) {
	var v int
	return v, json.NewDecoder(r.Body).Decode(&v) == nil
}
