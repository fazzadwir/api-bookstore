// Bookstore API: contoh REST API sederhana untuk belajar Go.
//
// Cara jalan: lihat README.md.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	_ "embed"
)

// Direktif embed memasukkan isi file ke dalam binary saat build,
// jadi di VPS tidak perlu menyalin folder docs/.
//
//go:embed docs/index.html
var docsHTML []byte

func main() {
	// 1. Baca konfigurasi dari environment variable.
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		slog.Error("DATABASE_URL wajib diisi, contoh: postgres://localhost:5432/bookstore")
		os.Exit(1)
	}
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	// 2. Buka koneksi ke database (pool = kumpulan koneksi yang dipakai bergantian).
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		slog.Error("DATABASE_URL tidak valid", "err", err)
		os.Exit(1)
	}
	cfg.ConnConfig.ConnectTimeout = 5 * time.Second // jangan menunggu lama saat DB mati
	db, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		slog.Error("gagal membuat koneksi database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	// Kosong di laptop. Di server, user contoh tidak boleh memakai password yang tertulis di repo.
	if err := replaceSeedPassword(context.Background(), db); err != nil {
		slog.Error("gagal mengganti password user contoh", "err", err)
		os.Exit(1)
	}

	handler, err := newHandler(db)
	if err != nil {
		slog.Error("JWT_SECRET tidak valid", "err", err)
		os.Exit(1)
	}

	// 3. Siapkan server HTTP. Timeout mencegah koneksi lambat menggantung selamanya.
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}

	// 4. Jalankan server di goroutine, supaya main() bisa menunggu sinyal stop.
	go func() {
		slog.Info("server berjalan", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	// 5. Tunggu Ctrl+C (SIGINT) atau `systemctl stop` (SIGTERM),
	//    lalu beri waktu request yang sedang berjalan untuk selesai.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	slog.Info("mematikan server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown error", "err", err)
	}
}

// newHandler = semua route, dengan pengecekan token login di depannya (auth.go).
func newHandler(db *pgxpool.Pool) (http.Handler, error) {
	secret, err := loadJWTSecret()
	if err != nil {
		return nil, err
	}
	return checkToken(db, secret, newMux(db, secret)), nil
}

// newMux mendaftarkan semua route. Dipisah supaya bisa dipakai di test.
func newMux(db *pgxpool.Pool, secret []byte) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Halaman dokumentasi + tester endpoint. File-nya ikut tertanam di binary.
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(docsHTML)
	})

	registerSwaggerRoute(mux) // Swagger UI di /swagger/

	registerBookRoutes(mux, db)
	registerCategoryRoutes(mux, db)
	registerCoverRoutes(mux, db)
	registerStoreRoutes(mux, db)             // etalase untuk pembeli, terbuka tanpa login
	registerStoreAuthRoutes(mux, db, secret) // akun pembeli
	registerStoreOrderRoutes(mux, db)
	registerOrderRoutes(mux, db)
	registerCustomerRoutes(mux, db)
	registerUserRoutes(mux, db)
	registerAuthRoutes(mux, db, secret)
	registerResetRoute(mux, db) // hanya aktif bila ALLOW_RESET=true

	return mux
}
