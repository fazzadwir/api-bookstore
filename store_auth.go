package main

// Akun pembeli: daftar, login, profil, dan alamat. Disimpan di tabel customers.
//
//	POST /store/auth/register   daftar, langsung login
//	POST /store/auth/login      membalas token
//	POST /store/auth/logout     mematikan semua token pembeli itu
//	GET  /store/me              profil sendiri
//	PUT  /store/me              ubah nama, telepon, dan alamat
//	PUT  /store/me/password     ganti password
//
// Token pembeli dan token staf (auth.go) tidak bisa saling dipakai: lihat Claims.Audience di jwt.go.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	storeAudience = "store"

	// Pendaftaran terbuka untuk umum dan langsung aktif, jadi jumlahnya dibatasi.
	maxRegistrationsPerHour = 100
)

// Account adalah profil pembeli yang dilihat pembeli itu sendiri.
type Account struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AccountResult adalah balasan daftar, login, dan ganti password.
type AccountResult struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	Customer  Account   `json:"customer"`
}

// ProfileInput sengaja tidak punya email: email dipakai untuk login, dan mengubahnya butuh
// verifikasi yang belum ada. Untuk sementara hanya staf yang bisa mengubahnya.
type ProfileInput struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

func (in *ProfileInput) validate() error {
	in.Name = strings.TrimSpace(cleanText(in.Name))
	in.Phone = strings.TrimSpace(cleanText(in.Phone))
	in.Address = strings.TrimSpace(cleanText(in.Address))
	switch {
	case in.Name == "":
		return errors.New("name wajib diisi")
	case utf8.RuneCountInString(in.Name) > 100:
		return errors.New("name maksimal 100 karakter")
	case in.Phone != "" && !validPhone(in.Phone):
		return errors.New("phone harus 8 sampai 15 angka")
	case utf8.RuneCountInString(in.Address) > 500:
		return errors.New("address maksimal 500 karakter")
	}
	return nil
}

// validPhone menerima angka dengan pemisah yang umum, misalnya "+62 812-3456-7890".
func validPhone(s string) bool {
	digits := 0
	for i, c := range s {
		switch {
		case c >= '0' && c <= '9':
			digits++
		case c == ' ' || c == '-' || (c == '+' && i == 0):
		default:
			return false
		}
	}
	return digits >= 8 && digits <= 15 && len(s) <= 25
}

type AccountRegister struct {
	ProfileInput
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (in *AccountRegister) validate() error {
	if err := in.ProfileInput.validate(); err != nil {
		return err
	}
	in.Email = strings.ToLower(strings.TrimSpace(cleanText(in.Email)))
	if !validEmail(in.Email) || len(in.Email) > 254 {
		return errors.New("email tidak valid")
	}
	return validatePassword(in.Password)
}

type PasswordInput struct {
	Current string `json:"current_password"`
	New     string `json:"new_password"`
}

// accountKey adalah kunci untuk menyimpan pembeli yang login di context request.
type accountKey struct{}

// currentAccount mengembalikan pembeli yang login. checkToken sudah memastikan akunnya ada.
func currentAccount(r *http.Request) Account {
	a, _ := r.Context().Value(accountKey{}).(Account)
	return a
}

const accountColumns = "id, name, email, phone, address, created_at, updated_at"

func scanAccount(row pgx.Row) (Account, error) {
	var a Account
	err := row.Scan(&a.ID, &a.Name, &a.Email, &a.Phone, &a.Address, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

// tokenAccount mencari pembeli pemilik token. Aturannya sama dengan tokenUser di auth.go.
func tokenAccount(ctx context.Context, db *pgxpool.Pool, secret []byte, token string) (Account, error) {
	c, err := parseToken(secret, token, time.Now())
	if err != nil {
		return Account{}, err
	}
	if c.Audience != storeAudience { // token staf
		return Account{}, errToken
	}
	a, err := scanAccount(db.QueryRow(ctx,
		"SELECT "+accountColumns+" FROM customers WHERE id = $1 AND token_version = $2 AND password_hash <> ''",
		c.UserID, c.Version))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && c.IssuedAt < a.CreatedAt.Unix()) {
		return Account{}, errToken
	}
	return a, err
}

// writeAccountToken membuat token untuk pembeli, lalu mengirimnya bersama profilnya.
func writeAccountToken(w http.ResponseWriter, secret []byte, status int, a Account, version int) {
	now := time.Now()
	expires := now.Add(tokenTTL)
	token, err := signToken(secret, Claims{
		UserID: a.ID, Version: version, IssuedAt: now.Unix(), Expires: expires.Unix(), Audience: storeAudience,
	})
	if err != nil {
		serverError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store") // token jangan tersimpan di cache
	writeJSON(w, status, AccountResult{Token: token, ExpiresAt: expires.UTC().Truncate(time.Second), Customer: a})
}

func registerStoreAuthRoutes(mux *http.ServeMux, db *pgxpool.Pool, secret []byte) {
	limiter := &loginLimiter{fails: map[string][]time.Time{}}

	// POST /store/auth/register
	mux.HandleFunc("POST /store/auth/register", func(w http.ResponseWriter, r *http.Request) {
		var in AccountRegister
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := in.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Email yang sudah dicatat staf juga ditolak: tanpa verifikasi email, siapa pun bisa mengaku
		// sebagai pembeli itu lalu melihat alamatnya.
		var recent int
		var taken bool
		err := db.QueryRow(r.Context(),
			`SELECT (SELECT COUNT(*) FROM customers WHERE password_hash <> '' AND created_at > now() - interval '1 hour'),
			        EXISTS (SELECT 1 FROM customers WHERE lower(email) = $1)`, in.Email).Scan(&recent, &taken)
		if err != nil {
			serverError(w, err)
			return
		}
		if taken {
			writeError(w, http.StatusConflict, "email sudah dipakai")
			return
		}
		if recent >= maxRegistrationsPerHour {
			writeError(w, http.StatusTooManyRequests, "terlalu banyak pendaftaran, coba lagi nanti")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			serverError(w, err)
			return
		}
		a, err := scanAccount(db.QueryRow(r.Context(),
			`INSERT INTO customers (name, email, phone, address, password_hash)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+accountColumns,
			in.Name, in.Email, in.Phone, in.Address, string(hash)))
		if isUniqueViolation(err) { // dua pendaftaran bersamaan dengan email yang sama
			writeError(w, http.StatusConflict, "email sudah dipakai")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		writeAccountToken(w, secret, http.StatusCreated, a, 0)
	})

	// POST /store/auth/login
	mux.HandleFunc("POST /store/auth/login", func(w http.ResponseWriter, r *http.Request) {
		in, ok := readLogin(w, r, limiter)
		if !ok {
			return
		}

		var id int64
		var version int
		hash := dummyHash()
		err := db.QueryRow(r.Context(),
			"SELECT id, token_version, password_hash FROM customers WHERE lower(email) = $1 AND password_hash <> ''",
			in.Email).Scan(&id, &version, &hash)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			serverError(w, err)
			return
		}
		// Email salah, belum punya akun, dan password salah sengaja dibalas sama persis.
		wrong := bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil
		if err != nil || wrong {
			limiter.fail(in.Email)
			writeError(w, http.StatusUnauthorized, "email atau password salah")
			return
		}
		limiter.reset(in.Email)

		a, err := scanAccount(db.QueryRow(r.Context(), "SELECT "+accountColumns+" FROM customers WHERE id = $1", id))
		if err != nil {
			serverError(w, err)
			return
		}
		writeAccountToken(w, secret, http.StatusOK, a, version)
	})

	// POST /store/auth/logout. Seperti logout staf: berlaku untuk semua perangkat.
	mux.HandleFunc("POST /store/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		_, err := db.Exec(r.Context(),
			"UPDATE customers SET token_version = token_version + 1 WHERE id = $1", currentAccount(r).ID)
		if err != nil {
			serverError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	// GET /store/me
	mux.HandleFunc("GET /store/me", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, currentAccount(r))
	})

	// PUT /store/me
	mux.HandleFunc("PUT /store/me", func(w http.ResponseWriter, r *http.Request) {
		var in ProfileInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := in.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		a, err := scanAccount(db.QueryRow(r.Context(),
			`UPDATE customers SET name = $1, phone = $2, address = $3, updated_at = now()
			 WHERE id = $4
			 RETURNING `+accountColumns,
			in.Name, in.Phone, in.Address, currentAccount(r).ID))
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, a)
	})

	// PUT /store/me/password. Semua token lama hangus, jadi balasannya token baru untuk perangkat ini.
	mux.HandleFunc("PUT /store/me/password", func(w http.ResponseWriter, r *http.Request) {
		var in PasswordInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if in.Current == "" {
			writeError(w, http.StatusBadRequest, "current_password wajib diisi")
			return
		}
		if err := validatePassword(in.New); err != nil {
			writeError(w, http.StatusBadRequest, "new_"+err.Error())
			return
		}

		a := currentAccount(r)
		// Batas percobaannya sama dengan login: token yang dicuri tidak bisa dipakai menebak password.
		if limiter.locked(a.Email) {
			writeError(w, http.StatusTooManyRequests, "terlalu banyak percobaan, coba lagi dalam 15 menit")
			return
		}
		var old string
		if err := db.QueryRow(r.Context(), "SELECT password_hash FROM customers WHERE id = $1", a.ID).Scan(&old); err != nil {
			serverError(w, err)
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(old), []byte(in.Current)) != nil {
			limiter.fail(a.Email)
			writeError(w, http.StatusForbidden, "password sekarang salah")
			return
		}
		limiter.reset(a.Email)

		hash, err := bcrypt.GenerateFromPassword([]byte(in.New), bcrypt.DefaultCost)
		if err != nil {
			serverError(w, err)
			return
		}
		// password_hash = $3 memastikan password tidak diganti dari perangkat lain di saat yang sama.
		var version int
		err = db.QueryRow(r.Context(),
			`UPDATE customers SET password_hash = $1, token_version = token_version + 1, updated_at = now()
			 WHERE id = $2 AND password_hash = $3
			 RETURNING token_version, updated_at`, string(hash), a.ID, old).Scan(&version, &a.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusForbidden, "password sekarang salah")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		writeAccountToken(w, secret, http.StatusOK, a, version)
	})
}
