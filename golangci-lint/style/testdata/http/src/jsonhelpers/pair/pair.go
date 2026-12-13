// Package pair decodes JSON in two handlers.
package pair

import (
	"encoding/json"
	"net/http"
)

func create(w http.ResponseWriter, r *http.Request) {
	_ = json.NewDecoder(r.Body).Decode(new(int)) // want "calling json.NewDecoder in a handler"
}

func update(w http.ResponseWriter, r *http.Request) {
	_ = json.NewDecoder(r.Body).Decode(new(int)) // want "calling json.NewDecoder in a handler"
}
