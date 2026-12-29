package main

// POST /reset: kosongkan semua tabel lalu isi ulang dengan data dummy dari seed.sql.
// Berguna setelah banyak orang mencoba insert/update/delete di halaman /docs.
//
// Endpoint ini menghapus SEMUA data, jadi hanya aktif bila env ALLOW_RESET=true.
// Jangan pernah aktifkan di database yang berisi data asli.

import (
	"context"
	_ "embed"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

//go:embed seed.sql
var seedSQL string

// seedPasswordHash adalah hash password "rahasia123" milik semua akun contoh di seed.sql.
const seedPasswordHash = "$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC"

// replaceSeedPassword mengganti password akun contoh, staf dan pembeli, dengan isi env SEED_PASSWORD.
//
// Password aslinya tertulis di repo yang public, jadi server yang bisa dibuka dari internet wajib
// mengisi SEED_PASSWORD. Dipanggil saat aplikasi mulai dan setiap reset. Password yang sudah
// diganti sendiri oleh pemilik akun tidak disentuh.
func replaceSeedPassword(ctx context.Context, db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}) error {
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		slog.Warn("SEED_PASSWORD kosong, akun contoh memakai password dari seed.sql: hanya untuk laptop")
		return nil
	}
	if len(password) < 12 || len(password) > 72 { // 72 = batas bcrypt
		return errors.New("SEED_PASSWORD harus 12 sampai 72 karakter")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	// token_version naik, supaya token yang dibuat dengan password lama ikut hangus.
	for _, table := range []string{"users", "customers"} {
		if _, err := db.Exec(ctx,
			"UPDATE "+table+" SET password_hash = $1, token_version = token_version + 1 WHERE password_hash = $2",
			string(hash), seedPasswordHash); err != nil {
			return err
		}
	}
	return nil
}

const resetTables = "users, books, categories, customers, orders, order_items"

// beginReset memulai transaksi yang sudah mengunci semua tabel.
//
// Mengunci tabel satu per satu bisa membuat reset dan pesanan yang sedang disimpan saling menunggu
// (deadlock), lalu salah satunya dibalas 500. Dengan NOWAIT, reset mendapat semuanya sekaligus, atau
// melepas yang sudah dipegang dan mencoba lagi sebentar kemudian.
func beginReset(ctx context.Context, db *pgxpool.Pool) (pgx.Tx, error) {
	for try := 1; ; try++ {
		tx, err := db.Begin(ctx)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, "LOCK TABLE "+resetTables+" IN ACCESS EXCLUSIVE MODE NOWAIT")
		if err == nil {
			return tx, nil
		}
		tx.Rollback(ctx)
		if !isLocked(err) || try == 100 { // sekitar 5 detik
			return nil, err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func registerResetRoute(mux *http.ServeMux, db *pgxpool.Pool) {
	if os.Getenv("ALLOW_RESET") != "true" {
		return // route tidak didaftarkan, jadi /reset merespons 404
	}

	// GET /reset hanya memberi tahu bahwa reset tersedia untuk pemanggil ini.
	// Halaman /docs memakainya untuk memutuskan tombol Reset ditampilkan atau tidak.
	// Staff mendapat 403, jadi tombolnya tersembunyi. POST dari staff sudah ditolak di checkToken.
	mux.HandleFunc("GET /reset", func(w http.ResponseWriter, r *http.Request) {
		if currentUser(r).Role != "admin" {
			writeError(w, http.StatusForbidden, "hanya admin yang boleh mengubah data")
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"enabled": true})
	})

	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		// Transaksi: bila salah satu langkah gagal, semua dibatalkan dan data lama tetap utuh.
		tx, err := beginReset(r.Context(), db)
		if err != nil {
			serverError(w, err)
			return
		}
		defer tx.Rollback(r.Context()) // tidak berpengaruh bila Commit sudah berhasil

		// Setelah reset, id 1 bisa milik orang lain. Versi token yang belum pernah dipakai membuat semua
		// token lama hangus. Memakai waktu saja tidak cukup, karena reset bisa ditekan dua kali per detik.
		var version int
		err = tx.QueryRow(r.Context(), `SELECT GREATEST(extract(epoch FROM now())::int,
			(SELECT COALESCE(MAX(token_version), 0) + 1 FROM users),
			(SELECT COALESCE(MAX(token_version), 0) + 1 FROM customers))`).Scan(&version)
		if err != nil {
			serverError(w, err)
			return
		}

		// RESTART IDENTITY: id dimulai lagi dari 1. CASCADE: ikut kosongkan tabel yang merujuk ke sini.
		if _, err := tx.Exec(r.Context(), "TRUNCATE "+resetTables+" RESTART IDENTITY CASCADE"); err != nil {
			serverError(w, err)
			return
		}
		// Tanpa argumen, pgx mengirim query apa adanya, jadi beberapa statement sekaligus bisa jalan.
		if _, err := tx.Exec(r.Context(), seedSQL); err != nil {
			serverError(w, err)
			return
		}
		if err := replaceSeedPassword(r.Context(), tx); err != nil {
			serverError(w, err)
			return
		}
		for _, table := range []string{"users", "customers"} {
			if _, err := tx.Exec(r.Context(), "UPDATE "+table+" SET token_version = $1", version); err != nil {
				serverError(w, err)
				return
			}
		}
		if err := tx.Commit(r.Context()); err != nil {
			serverError(w, err)
			return
		}

		removeAllCovers() // cover hasil upload tidak dipakai lagi

		writeJSON(w, http.StatusOK, map[string]string{"status": "data dikembalikan ke seed"})
	})
}
