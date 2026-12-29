package main

// POST /reset: kosongkan semua tabel lalu isi ulang dengan data dummy dari seed.sql.
// Berguna setelah banyak orang mencoba insert/update/delete di halaman /docs.
//
// Endpoint ini menghapus SEMUA data, jadi hanya aktif bila env ALLOW_RESET=true.
// Jangan pernah aktifkan di database yang berisi data asli.

import (
	_ "embed"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed seed.sql
var seedSQL string

func registerResetRoute(mux *http.ServeMux, db *pgxpool.Pool) {
	if os.Getenv("ALLOW_RESET") != "true" {
		return // route tidak didaftarkan, jadi /reset merespons 404
	}

	// GET /reset hanya memberi tahu bahwa reset tersedia untuk pemanggil ini.
	// Halaman /docs memakainya untuk memutuskan tombol Reset ditampilkan atau tidak.
	// Di VPS, Caddy menolak /reset (403) untuk user "dev", jadi tombolnya tersembunyi.
	mux.HandleFunc("GET /reset", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]bool{"enabled": true})
	})

	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		// Transaksi: bila salah satu langkah gagal, semua dibatalkan dan data lama tetap utuh.
		tx, err := db.Begin(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		defer tx.Rollback(r.Context()) // tidak berpengaruh bila Commit sudah berhasil

		// RESTART IDENTITY: id dimulai lagi dari 1. CASCADE: ikut kosongkan tabel yang merujuk ke sini.
		if _, err := tx.Exec(r.Context(), "TRUNCATE users, books, categories, customers RESTART IDENTITY CASCADE"); err != nil {
			serverError(w, err)
			return
		}
		// Tanpa argumen, pgx mengirim query apa adanya, jadi beberapa statement sekaligus bisa jalan.
		if _, err := tx.Exec(r.Context(), seedSQL); err != nil {
			serverError(w, err)
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			serverError(w, err)
			return
		}

		removeAllCovers() // cover hasil upload tidak dipakai lagi

		writeJSON(w, http.StatusOK, map[string]string{"status": "data dikembalikan ke seed"})
	})
}
