// Package middleware menyediakan middleware HTTP standar untuk semua API UNM.
//
// Urutan middleware yang disarankan:
//
//	Logger(RequestID(SecurityHeaders(handler)))
package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

type reqIDKey struct{}

// RequestID memastikan setiap permintaan punya X-Request-ID.
// Gunakan nilai dari klien bila ada dan panjangnya wajar (≤64), buat baru bila tidak.
// ID diteruskan ke respons dan ke konteks.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" || len(id) > 64 {
			b := make([]byte, 16)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), reqIDKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetRequestID mengambil X-Request-ID dari konteks request.
func GetRequestID(r *http.Request) string {
	if id, ok := r.Context().Value(reqIDKey{}).(string); ok {
		return id
	}
	return ""
}

// Logger mencatat setiap permintaan: metode, jalur, status, durasi, dan request ID.
func Logger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mulai := time.Now()
			rw := &statusWriter{ResponseWriter: w, kode: http.StatusOK}
			next.ServeHTTP(rw, r)
			log.Info("request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", rw.kode,
				"duration", time.Since(mulai).String(),
				"request_id", GetRequestID(r),
			)
		})
	}
}

// SecurityHeaders memasang header keamanan HTTP standar.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		h.Set("Content-Security-Policy",
			"default-src 'self'; base-uri 'self'; frame-ancestors 'none'; "+
				"form-action 'self'; object-src 'none'; img-src 'self' data:; "+
				"font-src 'self'; style-src 'self'; script-src 'self'; "+
				"connect-src 'self'; upgrade-insecure-requests")
		next.ServeHTTP(w, r)
	})
}

// Recovery menangkap panic dan menulis 500 tanpa menghentikan server.
func Recovery(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					log.Error("panic recovered", "error", err, "path", r.URL.Path,
						"request_id", GetRequestID(r))
					http.Error(w, `{"success":false,"error":{"code":"SERVER_ERROR","message":"Internal Server Error"}}`,
						http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// --- Rate Limiter ---

// RateLimiter menghitung permintaan per kunci dalam jendela waktu tetap.
type RateLimiter struct {
	mu  sync.Mutex
	isi map[string]*hitungan
}

type hitungan struct {
	jumlah int
	reset  time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{isi: map[string]*hitungan{}}
}

// TerlaluBanyak mengembalikan (true, sisaDetik) bila kunci sudah melampaui batas.
func (rl *RateLimiter) TerlaluBanyak(kunci string, batas int) (bool, int) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	h, ada := rl.isi[kunci]
	if !ada || time.Now().After(h.reset) {
		delete(rl.isi, kunci)
		return false, 0
	}
	if h.jumlah >= batas {
		sisa := int(time.Until(h.reset).Seconds() + 0.999)
		if sisa < 1 {
			sisa = 1
		}
		return true, sisa
	}
	return false, 0
}

// Tambah mencatat satu permintaan untuk kunci dalam jendela waktu.
func (rl *RateLimiter) Tambah(kunci string, jendela time.Duration) int {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	h, ada := rl.isi[kunci]
	if !ada || time.Now().After(h.reset) {
		h = &hitungan{reset: time.Now().Add(jendela)}
		rl.isi[kunci] = h
	}
	h.jumlah++
	return h.jumlah
}

// Bersihkan menghapus semua hitungan yang kedaluwarsa. Panggil berkala dari goroutine.
func (rl *RateLimiter) Bersihkan() {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	for k, h := range rl.isi {
		if time.Now().After(h.reset) {
			delete(rl.isi, k)
		}
	}
}

// HapusKunci menghapus hitungan untuk kunci tertentu (misalnya setelah login berhasil).
func (rl *RateLimiter) HapusKunci(kunci string) {
	rl.mu.Lock()
	delete(rl.isi, kunci)
	rl.mu.Unlock()
}

// --- helper internal ---

type statusWriter struct {
	http.ResponseWriter
	kode int
}

func (sw *statusWriter) WriteHeader(kode int) {
	sw.kode = kode
	sw.ResponseWriter.WriteHeader(kode)
}
