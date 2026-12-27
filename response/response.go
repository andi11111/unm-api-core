// Package response menyediakan envelope JSON standar untuk semua API UNM.
//
// Format:
//
//	{ "success": true,  "data": {...}, "meta": {...}, "request_id": "..." }
//	{ "success": false, "error": { "code": "...", "message": "..." }, "request_id": "..." }
package response

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// Meta opsional untuk paginasi dan informasi tambahan.
type Meta struct {
	Page    int `json:"page,omitempty"`
	PerPage int `json:"per_page,omitempty"`
	Total   int `json:"total,omitempty"`
}

type envelope struct {
	Success   bool   `json:"success"`
	Data      any    `json:"data,omitempty"`
	Meta      *Meta  `json:"meta,omitempty"`
	Error     *apiError `json:"error,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// OK menulis respons sukses 200 (atau kode yang diberikan).
func OK(w http.ResponseWriter, r *http.Request, data any, opts ...Option) {
	cfg := buildOpts(opts)
	kode := cfg.kode
	if kode == 0 {
		kode = http.StatusOK
	}
	tulis(w, r, kode, envelope{
		Success:   true,
		Data:      data,
		Meta:      cfg.meta,
		RequestID: reqID(r),
	})
}

// Created menulis respons 201.
func Created(w http.ResponseWriter, r *http.Request, data any) {
	OK(w, r, data, WithCode(http.StatusCreated))
}

// Fail menulis respons gagal dengan kode error dan pesan.
func Fail(w http.ResponseWriter, r *http.Request, kodeHTTP int, kodeError, pesan string) {
	tulis(w, r, kodeHTTP, envelope{
		Success:   false,
		Error:     &apiError{Code: kodeError, Message: pesan},
		RequestID: reqID(r),
	})
}

// Unauthorized menulis 401.
func Unauthorized(w http.ResponseWriter, r *http.Request) {
	Fail(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Token tidak valid atau belum disetel.")
}

// Forbidden menulis 403.
func Forbidden(w http.ResponseWriter, r *http.Request) {
	Fail(w, r, http.StatusForbidden, "FORBIDDEN", "Akses ditolak.")
}

// NotFound menulis 404.
func NotFound(w http.ResponseWriter, r *http.Request) {
	Fail(w, r, http.StatusNotFound, "NOT_FOUND", "Sumber daya tidak ditemukan.")
}

// MethodNotAllowed menulis 405.
func MethodNotAllowed(w http.ResponseWriter, r *http.Request) {
	Fail(w, r, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Metode tidak diizinkan.")
}

// TooManyRequests menulis 429 dengan header Retry-After.
func TooManyRequests(w http.ResponseWriter, r *http.Request, retryAfterDetik int) {
	w.Header().Set("Retry-After", itoa(retryAfterDetik))
	Fail(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Terlalu banyak permintaan. Coba lagi dalam beberapa detik.")
}

// ServerError menulis 500.
func ServerError(w http.ResponseWriter, r *http.Request) {
	Fail(w, r, http.StatusInternalServerError, "SERVER_ERROR", "Terjadi galat di server.")
}

func tulis(w http.ResponseWriter, _ *http.Request, kode int, isi envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(kode)
	_ = json.NewEncoder(w).Encode(isi)
}

func reqID(r *http.Request) string {
	// Dibaca dari header respons yang sudah dipasang middleware RequestID.
	return r.Header.Get("X-Request-ID")
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

// --- opsi ---

type options struct {
	kode int
	meta *Meta
}

type Option func(*options)

func WithCode(kode int) Option      { return func(o *options) { o.kode = kode } }
func WithMeta(meta *Meta) Option    { return func(o *options) { o.meta = meta } }

func buildOpts(opts []Option) options {
	o := options{}
	for _, fn := range opts {
		fn(&o)
	}
	return o
}
