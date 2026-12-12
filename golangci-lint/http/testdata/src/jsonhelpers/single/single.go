// Package single decodes JSON in one handler only: a shared helper would
// have no other caller.
package single

import (
	"encoding/json"
	"io"
	"net/http"
)

func complete(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	var failure map[string]any
	_ = json.Unmarshal(body, &failure)
}

// write encodes outside a handler.
func write(w http.ResponseWriter, v any) error {
	return json.NewEncoder(w).Encode(v)
}
