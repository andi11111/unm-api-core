// Package health menyediakan handler health check standar untuk semua API UNM.
//
// Respons:
//
//	GET /health → 200 { "status": "ok", "service": "nama-service" }
package health

import (
	"encoding/json"
	"net/http"
	"time"
)

type status struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Timestamp string `json:"timestamp"`
}

// Handler mengembalikan http.HandlerFunc untuk endpoint /health.
// Pasang di mux tanpa middleware auth agar load balancer bisa memeriksanya.
func Handler(namaService string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(status{
			Status:    "ok",
			Service:   namaService,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		})
	}
}
