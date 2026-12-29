package main

// Helper kecil yang dipakai semua handler, supaya format response selalu seragam.

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
)

const maxBodyBytes = 1 << 20 // 1 MB

// writeJSON mengirim response JSON dengan status code tertentu.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError mengirim error dengan format {"error": "..."}.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// serverError mencatat error asli ke log, tapi client hanya menerima pesan umum.
// Detail error database tidak boleh bocor ke client.
func serverError(w http.ResponseWriter, err error) {
	slog.Error("internal error", "err", err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

// decodeJSON membaca body request ke dalam dst. Body dibatasi 1 MB.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		return errors.New("body harus JSON yang valid")
	}
	// Decode berhenti setelah satu nilai. Bila masih ada sisa, body-nya bukan satu JSON yang utuh.
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("body harus JSON yang valid")
	}
	return nil
}

// parseID mengambil {id} dari path dan memastikan nilainya bilangan bulat positif.
func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("id harus bilangan bulat positif")
	}
	return id, nil
}

// Page menyimpan parameter pagination dari query ?page=&limit=.
type Page struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

// Offset = jumlah baris yang dilewati sebelum halaman ini.
func (p Page) Offset() int { return (p.Page - 1) * p.Limit }

// maxPage membuat hitungan Offset tidak pernah meluap menjadi angka negatif.
const maxPage = 1_000_000

// parsePage membaca ?page= (default 1) dan ?limit= (default 10, maksimum 100).
func parsePage(r *http.Request) (Page, error) {
	p := Page{Page: 1, Limit: 10}
	q := r.URL.Query()

	if s := q.Get("page"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return p, errors.New("page harus bilangan bulat >= 1")
		}
		if n > maxPage {
			return p, errors.New("page maksimal 1000000")
		}
		p.Page = n
	}
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 {
			return p, errors.New("limit harus bilangan bulat >= 1")
		}
		p.Limit = min(n, 100)
	}
	return p, nil
}

// List adalah bentuk response untuk endpoint list: {"data": [...], "meta": {...}}.
type List[T any] struct {
	Data []T  `json:"data"`
	Meta Page `json:"meta"`
}

// isUniqueViolation bernilai true bila error berasal dari constraint UNIQUE di Postgres.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// isForeignKeyViolation bernilai true bila data yang dirujuk tidak ada, atau masih dipakai data lain.
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// isCheckViolation bernilai true bila data melanggar aturan CHECK di schema.sql.
func isCheckViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514"
}

// isLocked bernilai true bila LOCK ... NOWAIT gagal karena tabelnya sedang dipakai.
func isLocked(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "55P03"
}

// Optional membedakan field JSON yang tidak dikirim (Set = false) dari yang dikirim null
// (Set = true, Value = nil). Struct biasa tidak bisa membedakan keduanya.
type Optional[T any] struct {
	Set   bool
	Value *T
}

// UnmarshalJSON hanya dipanggil bila field-nya ada di body.
func (o *Optional[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	return json.Unmarshal(b, &o.Value)
}

// cleanText membuang karakter yang tidak bisa disimpan Postgres (NUL dan UTF-8 rusak).
// Tanpa ini, ?q=%00 dari siapa pun berakhir sebagai error 500.
func cleanText(s string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(s, ""), "\x00", "")
}

// trimText merapikan satu isian teks dari client. Pakai ini untuk semua teks yang akan disimpan.
func trimText(s string) string { return strings.TrimSpace(cleanText(s)) }

// Batas panjang teks, dalam karakter. Batas alamat dan telepon sama untuk customer dan pembeli.
const (
	maxName    = 100
	maxPhone   = 25
	maxAddress = 500
	maxTitle   = 200 // judul, penulis, dan penerbit buku
)

func tooLong(s string, limit int) bool { return utf8.RuneCountInString(s) > limit }

// validEmail sengaja dibuat sederhana: cukup ada "@" di tengah. Panjangnya dibatasi, karena email
// ikut disimpan di index database dan index tidak bisa memuat teks yang sangat panjang.
func validEmail(s string) bool {
	i := strings.Index(s, "@")
	return i > 0 && i < len(s)-1 && len(s) <= 254
}
