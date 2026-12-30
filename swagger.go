package main

// Halaman Swagger UI di /swagger/: dokumentasi API dengan tombol "Try it out".
// Isinya dibaca dari docs/swagger/openapi.json. Tambah atau ubah endpoint? Ubah juga file itu.
//
// swagger-ui-bundle.js dan swagger-ui.css adalah Swagger UI 5.36.0 (Apache-2.0), disimpan di
// repo supaya halaman ini tidak bergantung pada CDN. File itu tidak perlu dibaca atau diubah.

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed docs/swagger
var swaggerFiles embed.FS

func registerSwaggerRoute(mux *http.ServeMux) {
	// /swagger otomatis dialihkan ke /swagger/ oleh ServeMux.
	files, err := fs.Sub(swaggerFiles, "docs/swagger")
	if err != nil {
		panic(err) // hanya terjadi bila nama folder di atas salah ketik
	}
	mux.Handle("GET /swagger/", http.StripPrefix("/swagger/", http.FileServerFS(files)))
}
