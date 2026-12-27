// Package docs menyajikan dokumentasi API yang bisa dibaca mesin (OpenAPI 3.1)
// dan manusia (Swagger UI) secara seragam untuk semua layanan UNM.
//
// Pemakaian di tiap layanan:
//
//	//go:embed openapi.json
//	var spekOpenAPI []byte
//
//	mux.HandleFunc("GET /api/openapi.json", docs.Spec(spekOpenAPI))
//	mux.HandleFunc("GET /api/docs", docs.SwaggerUI("EDOM V2 API", "/api/openapi.json"))
//
// Aset Swagger UI dimuat dari CDN jsDelivr (versi dipaku), jadi tidak ada berkas
// statis yang perlu dibundel. Kedua endpoint sengaja TANPA autentikasi: spesifikasi
// adalah kontrak publik antar-layanan, bukan rahasia. Yang rahasia adalah token,
// dan token tidak pernah muncul di spesifikasi.
package docs

import (
	"net/http"
	"strings"
)

// versiSwaggerUI dipaku agar tampilan dan perilaku tidak berubah diam-diam saat CDN
// merilis versi baru. Naikkan secara sadar ketika memang ingin memperbarui.
const versiSwaggerUI = "5.17.14"

// Spec mengembalikan handler yang menyajikan spesifikasi OpenAPI apa adanya. Isi
// di-embed saat kompilasi, jadi tidak ada I/O berkas saat permintaan datang.
func Spec(spek []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=300")
		_, _ = w.Write(spek)
	}
}

// SwaggerUI mengembalikan handler halaman Swagger UI yang menunjuk spesifikasi di
// specURL. judul tampil di tab peramban.
func SwaggerUI(judul, specURL string) http.HandlerFunc {
	halaman := strings.NewReplacer(
		"{{JUDUL}}", escHTML(judul),
		"{{SPEC_URL}}", escAtribut(specURL),
		"{{VERSI}}", versiSwaggerUI,
	).Replace(templatSwagger)
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(halaman))
	}
}

// escHTML dan escAtribut menutup jalur injeksi dari judul/URL yang disisipkan ke
// template. Keduanya biasanya konstanta milik layanan, tetapi tetap ditapis supaya
// tidak ada asumsi tersembunyi tentang pemanggil.
func escHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func escAtribut(s string) string {
	return strings.NewReplacer("&", "&amp;", `"`, "&quot;", "'", "&#39;", "<", "&lt;", ">", "&gt;").Replace(s)
}

const templatSwagger = `<!doctype html>
<html lang="id">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{JUDUL}}</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@{{VERSI}}/swagger-ui.css">
  <style>body{margin:0;background:#fafafa}</style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@{{VERSI}}/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: "{{SPEC_URL}}",
        dom_id: "#swagger-ui",
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis],
        layout: "BaseLayout"
      });
    };
  </script>
</body>
</html>`
