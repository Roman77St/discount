package handler

import (
	"net/http"
)

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	data := "Request: " + r.Host + " " + r.Method + " " + r.URL.Path
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK\n\n"))
	w.Write([]byte(data))
}