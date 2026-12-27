// Package auth menyediakan helper autentikasi token standar untuk API UNM.
package auth

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// TokenDibawa mengambil Bearer token dari header Authorization atau X-Api-Token.
// Prioritas: Authorization: Bearer ... → X-Api-Token.
func TokenDibawa(r *http.Request) string {
	if h := r.Header.Get("Authorization"); len(h) > 7 &&
		strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return strings.TrimSpace(r.Header.Get("X-Api-Token"))
}

// TokenCocok membandingkan token dalam waktu konstan untuk mencegah timing attack.
// Token kosong di konfigurasi tidak pernah cocok — lebih baik fitur mati daripada
// hidup tanpa pengaman.
func TokenCocok(dibawa, benar string) bool {
	return benar != "" && dibawa != "" &&
		subtle.ConstantTimeCompare([]byte(dibawa), []byte(benar)) == 1
}

// Sah mengembalikan true bila token pada request cocok dengan token yang dikonfigurasi.
func Sah(r *http.Request, tokenKonfigurasi string) bool {
	return TokenCocok(TokenDibawa(r), tokenKonfigurasi)
}

// KlienDari membaca nama klien pemanggil dari header X-Client-Name.
// Dipakai untuk log dan audit — bukan autentikasi.
func KlienDari(r *http.Request) string {
	nama := strings.TrimSpace(r.Header.Get("X-Client-Name"))
	if nama == "" {
		return "unknown"
	}
	return nama
}
