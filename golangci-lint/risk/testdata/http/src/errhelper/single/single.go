package single

import "net/http"

func serverError(w http.ResponseWriter) {
	http.Error(w, "internal", http.StatusInternalServerError)
	w.WriteHeader(http.StatusInternalServerError)
}
