package app

import (
	"encoding/json"
	"net/http"
)

func testHandler(w http.ResponseWriter, r *http.Request) {
	_ = json.NewEncoder(w).Encode(1)
}
