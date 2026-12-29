package main

// Cover buku: upload, tampil, dan hapus.
//
// Database hanya menyimpan nama file-nya. Gambarnya ada di folder COVER_DIR, dan nama file selalu
// dibuat server. Nama file dari client tidak pernah dipakai, supaya client tidak bisa menulis atau
// membaca file di luar folder itu.

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg" // mendaftarkan pembaca JPEG dan PNG untuk image.Decode
	_ "image/png"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxCoverBytes = 2 << 20 // 2 MB
	maxCoverSide  = 4000    // piksel
)

// Cover untuk data contoh di seed.sql. Ikut tertanam di binary, jadi tidak perlu disalin ke server.
//
//go:embed seed_covers/*.png
var seedCovers embed.FS

// Nama file hasil upload: 32 huruf acak, lalu .jpg atau .png.
var coverName = regexp.MustCompile(`^[0-9a-f]{32}\.(jpg|png)$`)

func coverDir() string {
	if dir := os.Getenv("COVER_DIR"); dir != "" {
		return dir
	}
	return "covers"
}

var decoding sync.Mutex

// readable membuka seluruh gambar, supaya gambar yang terpotong tidak menjadi cover. Gambar 4000 x 4000
// butuh puluhan MB memori selama dibuka, jadi dikerjakan satu per satu.
func readable(data []byte) bool {
	decoding.Lock()
	defer decoding.Unlock()
	_, _, err := image.Decode(bytes.NewReader(data))
	return err == nil
}

// saveCover menyimpan gambar dengan nama baru yang acak, lalu mengembalikan namanya.
func saveCover(data []byte, ext string) (string, error) {
	if err := os.MkdirAll(coverDir(), 0o755); err != nil {
		return "", err
	}
	random := make([]byte, 16)
	rand.Read(random)
	name := hex.EncodeToString(random) + ext

	// Tulis ke nama sementara dulu. Rename terjadi sekaligus, jadi file yang baru setengah
	// tertulis (misalnya karena disk penuh) tidak pernah terlihat sebagai cover.
	path := filepath.Join(coverDir(), name)
	err := os.WriteFile(path+".tmp", data, 0o644)
	if err == nil {
		err = os.Rename(path+".tmp", path)
	}
	if err != nil {
		os.Remove(path + ".tmp")
		return "", err
	}
	return name, nil
}

// removeCover menghapus file hasil upload. Cover contoh dan nama kosong dilewati.
// Gagal menghapus hanya dicatat: datanya sudah benar, yang tersisa cuma file yang tidak dipakai.
func removeCover(name string) {
	if !coverName.MatchString(name) {
		return
	}
	if err := os.Remove(filepath.Join(coverDir(), name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("cover lama tidak terhapus", "file", name, "err", err)
	}
}

// removeAllCovers dipakai setelah data direset. File lain di folder itu tidak disentuh.
func removeAllCovers() {
	files, _ := os.ReadDir(coverDir()) // folder belum ada = belum pernah ada upload
	for _, f := range files {
		removeCover(f.Name())
	}
}

// setCover mengganti cover di database dan mengembalikan nama file yang lama.
func setCover(ctx context.Context, db *pgxpool.Pool, id int64, name string) (old string, err error) {
	// "old" dibaca dan dikunci dulu, karena RETURNING hanya mengembalikan nilai yang baru.
	err = db.QueryRow(ctx,
		`UPDATE books b SET cover = $1, updated_at = now()
		 FROM (SELECT id, cover FROM books WHERE id = $2 FOR UPDATE) old
		 WHERE b.id = old.id
		 RETURNING old.cover`, name, id).Scan(&old)
	return old, err
}

func registerCoverRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// GET /covers/{file}: terbuka tanpa login, karena <img> di browser tidak bisa mengirim token.
	mux.HandleFunc("GET /covers/{file}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("file")
		w.Header().Set("X-Content-Type-Options", "nosniff") // browser jangan menebak jenis file

		if coverName.MatchString(name) {
			path := filepath.Join(coverDir(), name)
			if _, err := os.Stat(path); err == nil {
				// Setiap upload memakai nama baru, jadi isi satu alamat tidak pernah berubah.
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				http.ServeFile(w, r, path)
				return
			}
		} else if _, err := fs.Stat(seedCovers, "seed_covers/"+name); err == nil {
			w.Header().Set("Cache-Control", "public, max-age=86400")
			http.ServeFileFS(w, r, seedCovers, "seed_covers/"+name)
			return
		}
		writeError(w, http.StatusNotFound, "cover not found")
	})

	// PUT /books/{id}/cover: body berisi gambar langsung, bukan JSON.
	mux.HandleFunc("PUT /books/{id}/cover", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if _, err := getBook(r.Context(), db, id); err != nil {
			writeBookError(w, err)
			return
		}

		// Batas waktu server hanya 10 detik, terlalu singkat untuk 2 MB dari koneksi lambat.
		rc := http.NewResponseController(w)
		rc.SetReadDeadline(time.Now().Add(time.Minute))
		rc.SetWriteDeadline(time.Now().Add(time.Minute + 10*time.Second))

		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxCoverBytes))
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "cover maksimal 2 MB")
			return
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, "upload terputus")
			return
		}

		// Jenis file dibaca dari isinya. Content-Type dan nama file dari client bisa bohong.
		// DecodeConfig hanya membaca ukuran, jadi gambar raksasa tidak sempat memenuhi memori.
		cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
		ext := map[string]string{"jpeg": ".jpg", "png": ".png"}[format]
		if err != nil || ext == "" {
			writeError(w, http.StatusUnsupportedMediaType, "cover harus gambar JPEG atau PNG")
			return
		}
		if cfg.Width > maxCoverSide || cfg.Height > maxCoverSide {
			writeError(w, http.StatusBadRequest, "cover maksimal 4000 x 4000 piksel")
			return
		}

		if !readable(data) {
			writeError(w, http.StatusUnsupportedMediaType, "gambar rusak atau terpotong")
			return
		}

		name, err := saveCover(data, ext)
		if err != nil {
			serverError(w, err)
			return
		}
		old, err := setCover(r.Context(), db, id, name)
		if err != nil {
			removeCover(name) // database batal berubah, jadi file barunya tidak dipakai
			writeBookError(w, err)
			return
		}
		removeCover(old)

		b, err := getBook(r.Context(), db, id)
		if err != nil {
			writeBookError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, b)
	})

	// DELETE /books/{id}/cover
	mux.HandleFunc("DELETE /books/{id}/cover", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		old, err := setCover(r.Context(), db, id, "")
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "book not found")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		removeCover(old)
		w.WriteHeader(http.StatusNoContent) // buku tanpa cover juga 204
	})
}
