package main

// Akun staf: daftar sendiri, disetujui admin, lalu login dengan token.
//
//	POST /auth/register        staf mendaftar, akun berstatus pending
//	POST /users/{id}/approve   admin menyetujui, status menjadi active
//	POST /auth/login           membalas token JWT (jwt.go)
//	GET  /auth/me              siapa pemilik token
//	POST /auth/logout          mematikan semua token user itu
//
// Setelah login, client mengirim token di setiap request: Authorization: Bearer <token>.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	tokenTTL = 8 * time.Hour // kira-kira satu hari kerja

	maxPending = 100 // pendaftar yang belum disetujui; lebih dari ini pendaftaran ditutup sementara

	maxLoginFails   = 5 // salah password berturut-turut sebelum email dikunci sementara
	loginLockWindow = 15 * time.Minute
)

// RegisterInput sengaja TIDAK punya field role. Bila client mengirim "role": "admin",
// nilainya diabaikan: pendaftar selalu menjadi staff.
type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResult adalah balasan POST /auth/login.
type LoginResult struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      User      `json:"user"`
}

// userKey adalah kunci untuk menyimpan user yang login di context request.
type userKey struct{}

// tokenUser mencari pemilik token. Token dianggap tidak berlaku bila user sudah dihapus, belum
// aktif, sudah logout atau ganti password (token_version naik), atau data direset setelah login.
func tokenUser(ctx context.Context, db *pgxpool.Pool, secret []byte, token string) (User, error) {
	c, err := parseToken(secret, token, time.Now())
	if err != nil {
		return User{}, err
	}
	if c.Audience != "" { // token pembeli
		return User{}, errToken
	}
	u, err := scanUser(db.QueryRow(ctx,
		"SELECT "+userColumns+" FROM users WHERE id = $1 AND token_version = $2 AND status = 'active'",
		c.UserID, c.Version))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && c.IssuedAt < u.CreatedAt.Unix()) {
		return User{}, errToken
	}
	return u, err
}

// isPublic menentukan endpoint yang bisa dibuka tanpa login. Endpoint baru otomatis butuh login,
// kecuali sengaja ditambahkan di sini.
func isPublic(path string) bool {
	switch path {
	case "/health", "/docs", "/swagger", "/auth/register", "/auth/login",
		"/store/books", "/store/categories", "/store/auth/register", "/store/auth/login":
		return true
	}
	return strings.HasPrefix(path, "/swagger/") || // halaman dokumentasi
		strings.HasPrefix(path, "/covers/") || // <img> tidak bisa mengirim token
		strings.HasPrefix(path, "/store/books/") // etalase untuk pembeli (store.go)
}

// checkToken berjalan sebelum semua route, dan menjadi satu-satunya penjaga API:
//   - endpoint di isPublic: diteruskan, token tidak dibaca
//   - tanpa token atau token salah: 401
//   - /store/ selain itu: hanya token pembeli (store_auth.go), dan token staf ditolak
//   - staff hanya boleh membaca, sedangkan mengubah data (POST, PUT, DELETE) hanya admin
func checkToken(db *pgxpool.Pool, secret []byte, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublic(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}

		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		if !strings.EqualFold(scheme, "Bearer") {
			writeError(w, http.StatusUnauthorized, "belum login")
			return
		}
		token = strings.TrimSpace(token)

		if strings.HasPrefix(r.URL.Path, "/store/") {
			a, err := tokenAccount(r.Context(), db, secret, token)
			if errors.Is(err, errToken) {
				writeError(w, http.StatusUnauthorized, err.Error())
				return
			}
			if err != nil {
				serverError(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), accountKey{}, a)))
			return
		}

		u, err := tokenUser(r.Context(), db, secret, token)
		if errors.Is(err, errToken) {
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		readOnly := r.Method == http.MethodGet || r.Method == http.MethodHead
		if u.Role != "admin" && !readOnly && !strings.HasPrefix(r.URL.Path, "/auth/") {
			writeError(w, http.StatusForbidden, "hanya admin yang boleh mengubah data")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}

// currentUser mengembalikan user yang login. checkToken sudah memastikan user-nya ada.
func currentUser(r *http.Request) User {
	u, _ := r.Context().Value(userKey{}).(User)
	return u
}

// loginLimiter menghitung login gagal per email. Disimpan di memori: cukup untuk satu server,
// dan kosong lagi saat aplikasi di-restart.
type loginLimiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
}

// recent membuang catatan yang sudah lewat waktunya. Panggil hanya saat mu terkunci.
func (l *loginLimiter) recent(email string) []time.Time {
	var keep []time.Time
	for _, t := range l.fails[email] {
		if time.Since(t) < loginLockWindow {
			keep = append(keep, t)
		}
	}
	if len(keep) == 0 {
		delete(l.fails, email)
		return nil
	}
	l.fails[email] = keep
	return keep
}

func (l *loginLimiter) locked(email string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(email)) >= maxLoginFails
}

func (l *loginLimiter) fail(email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.fails) > 10_000 { // jangan biarkan email acak memenuhi memori
		clear(l.fails)
	}
	l.fails[email] = append(l.recent(email), time.Now())
}

func (l *loginLimiter) reset(email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, email)
}

// readLogin membaca email dan password dari body, lalu menolak email yang sedang dikunci.
// Dipakai login staf dan login pembeli. ok = false berarti error-nya sudah dikirim.
func readLogin(w http.ResponseWriter, r *http.Request, limiter *loginLimiter) (in LoginInput, ok bool) {
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return in, false
	}
	in.Email = strings.ToLower(strings.TrimSpace(cleanText(in.Email)))
	switch {
	case in.Email == "":
		writeError(w, http.StatusBadRequest, "email wajib diisi")
	case in.Password == "":
		writeError(w, http.StatusBadRequest, "password wajib diisi")
	case limiter.locked(in.Email):
		writeError(w, http.StatusTooManyRequests, "terlalu banyak percobaan, coba lagi dalam 15 menit")
	default:
		return in, true
	}
	return in, false
}

// dummyHash dipakai saat email tidak terdaftar, supaya lama prosesnya sama dengan password salah.
// Tanpa ini, penyerang bisa menebak email yang terdaftar dari kecepatan respons.
var dummyHash = sync.OnceValue(func() string {
	hash, err := bcrypt.GenerateFromPassword([]byte("bukan password siapa pun"), bcrypt.DefaultCost)
	if err != nil {
		panic(err) // hanya terjadi bila sumber angka acak sistem rusak
	}
	return string(hash)
})

func registerAuthRoutes(mux *http.ServeMux, db *pgxpool.Pool, secret []byte) {
	limiter := &loginLimiter{fails: map[string][]time.Time{}}
	dummyHash() // disiapkan sekarang, supaya login pertama tidak lebih lambat

	// POST /auth/register
	mux.HandleFunc("POST /auth/register", func(w http.ResponseWriter, r *http.Request) {
		var in RegisterInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		// Aturan isiannya sama dengan POST /users, jadi pakai validasi yang sama.
		user := UserInput{Name: in.Name, Email: in.Email, Password: in.Password, Role: "staff"}
		if err := user.validate(true); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Pendaftaran terbuka untuk umum, jadi jangan biarkan pendaftar palsu memenuhi database.
		var pending int
		if err := db.QueryRow(r.Context(), "SELECT COUNT(*) FROM users WHERE status = 'pending'").Scan(&pending); err != nil {
			serverError(w, err)
			return
		}
		if pending >= maxPending {
			writeError(w, http.StatusTooManyRequests, "terlalu banyak pendaftar yang belum disetujui, coba lagi nanti")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
		if err != nil {
			serverError(w, err)
			return
		}
		u, err := scanUser(db.QueryRow(r.Context(),
			`INSERT INTO users (name, email, password_hash, role, status)
			 VALUES ($1, $2, $3, 'staff', 'pending')
			 RETURNING `+userColumns,
			user.Name, user.Email, string(hash)))
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "email sudah dipakai")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, u)
	})

	// POST /auth/login
	mux.HandleFunc("POST /auth/login", func(w http.ResponseWriter, r *http.Request) {
		in, ok := readLogin(w, r, limiter)
		if !ok {
			return
		}

		var id int64
		var version int
		hash := dummyHash()
		err := db.QueryRow(r.Context(),
			"SELECT id, token_version, password_hash FROM users WHERE email = $1", in.Email).Scan(&id, &version, &hash)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			serverError(w, err)
			return
		}
		// Email salah dan password salah sengaja dibalas sama persis.
		wrong := bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil
		if err != nil || wrong {
			limiter.fail(in.Email)
			writeError(w, http.StatusUnauthorized, "email atau password salah")
			return
		}
		limiter.reset(in.Email)

		u, err := scanUser(db.QueryRow(r.Context(), "SELECT "+userColumns+" FROM users WHERE id = $1", id))
		if err != nil {
			serverError(w, err)
			return
		}
		if u.Status != "active" {
			writeError(w, http.StatusForbidden, "akun menunggu persetujuan admin")
			return
		}

		now := time.Now()
		expires := now.Add(tokenTTL)
		token, err := signToken(secret, Claims{UserID: u.ID, Version: version, IssuedAt: now.Unix(), Expires: expires.Unix()})
		if err != nil {
			serverError(w, err)
			return
		}
		w.Header().Set("Cache-Control", "no-store") // token jangan tersimpan di cache
		writeJSON(w, http.StatusOK, LoginResult{Token: token, ExpiresAt: expires.UTC().Truncate(time.Second), User: u})
	})

	// GET /auth/me
	mux.HandleFunc("GET /auth/me", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, currentUser(r))
	})

	// POST /auth/logout. JWT tidak bisa ditarik satu per satu, jadi semua token user ini dimatikan:
	// logout di satu perangkat berarti logout di semua perangkat.
	mux.HandleFunc("POST /auth/logout", func(w http.ResponseWriter, r *http.Request) {
		_, err := db.Exec(r.Context(), "UPDATE users SET token_version = token_version + 1 WHERE id = $1", currentUser(r).ID)
		if err != nil {
			serverError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	// POST /users/{id}/approve. Hanya admin, karena staff sudah ditolak di checkToken.
	// Menolak pendaftar = DELETE /users/{id}.
	mux.HandleFunc("POST /users/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		u, err := scanUser(db.QueryRow(r.Context(),
			"UPDATE users SET status = 'active', updated_at = now() WHERE id = $1 RETURNING "+userColumns, id))
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, u) // akun yang sudah aktif tetap aktif
	})
}
