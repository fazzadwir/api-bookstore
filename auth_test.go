package main

// Test alur akun staf: daftar, login dengan token, logout.
// Butuh TEST_DATABASE_URL seperti api_test.go, kecuali TestToken dan TestJWTSecret.

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	andi  = `{"name":"Andi","email":"andi@toko.id","password":"rahasia123","role":"admin"}`
	fitri = `{"name":"Fitri","email":"Fitri@Toko.id","password":"rahasia123"}`
	buku  = `{"title":"T","author":"A","price":1,"stock":1}`
)

// expectAs seperti expect, tetapi mengirim token login.
func expectAs(t *testing.T, h http.Handler, token, method, path, body string, want int) string {
	t.Helper()
	code, resp := doAs(t, h, token, method, path, body)
	if code != want {
		t.Fatalf("%s %s: status = %d, want %d, body %s", method, path, code, want, resp)
	}
	return resp
}

// doAs mengirim request dengan token, lalu mengembalikan status dan body.
func doAs(t testing.TB, h http.Handler, token, method, path, body string) (int, string) {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	checkContract(t, method, path, rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	return rec.Code, rec.Body.String()
}

// login mengembalikan token, dan gagal bila statusnya bukan 200.
func login(t *testing.T, h http.Handler, email, password string) string {
	t.Helper()
	body := expect(t, h, "POST", "/auth/login", fmt.Sprintf(`{"email":%q,"password":%q}`, email, password), 200)
	res := decode[LoginResult](t, body)
	if res.Token == "" || res.User.ID == 0 || time.Until(res.ExpiresAt) < 7*time.Hour {
		t.Fatalf("login = %s", body)
	}
	return res.Token
}

func TestRegisterLogin(t *testing.T) {
	h, _ := setup(t)

	// Mendaftar: selalu staff, email dikecilkan, password tidak bocor.
	body := expect(t, h, "POST", "/auth/register", fitri, 201)
	u := decode[User](t, body)
	if u.Role != "staff" || u.Email != "fitri@toko.id" || strings.Contains(body, "password") {
		t.Errorf("register = %s", body)
	}
	expect(t, h, "POST", "/auth/register", fitri, 409)

	// Langsung bisa login, tetapi hanya untuk membaca.
	staff := login(t, h, " FITRI@toko.id ", "rahasia123")
	if me := decode[User](t, expectAs(t, h, staff, "GET", "/auth/me", "", 200)); me.ID != u.ID {
		t.Errorf("me = %+v", me)
	}
	expectAs(t, h, staff, "GET", "/books", "", 200)
	expectAs(t, h, staff, "POST", "/users", budi, 403)
}

func TestRegisterCannotChooseRole(t *testing.T) {
	h, _ := setup(t)
	u := decode[User](t, expect(t, h, "POST", "/auth/register",
		`{"name":"X","email":"x@toko.id","password":"rahasia123","role":"admin"}`, 201))
	if u.Role != "staff" {
		t.Errorf("pendaftar bisa memilih role: %+v", u)
	}
}

func TestRegisterValidation(t *testing.T) {
	h, _ := setup(t)
	for _, body := range []string{
		`{"name":"","email":"a@b.c","password":"rahasia123"}`,
		`{"name":"A","email":"bukan-email","password":"rahasia123"}`,
		`{"name":"A","email":"a@b.c"}`,
		`{"name":"A","email":"a@b.c","password":"123"}`,
		`{rusak`,
	} {
		expect(t, h, "POST", "/auth/register", body, 400)
	}
}

// Hak akses per role: staff mengelola data toko, sedangkan user dan reset khusus admin.
func TestTokenRoles(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/users", andi, 201)
	expect(t, h, "POST", "/users", budi, 201)
	expect(t, h, "POST", "/books", buku, 201)
	admin := login(t, h, "andi@toko.id", "rahasia123")
	staff := login(t, h, "budi@toko.id", "rahasia123")

	for _, path := range []string{"/books", "/books/1", "/customers", "/users"} {
		expectAs(t, h, staff, "GET", path, "", 200)
	}
	expectAs(t, h, staff, "POST", "/books", buku, 201)
	expectAs(t, h, staff, "PUT", "/books/2", buku, 200)
	expectAs(t, h, staff, "DELETE", "/books/2", "", 204)
	expectAs(t, h, staff, "POST", "/categories", `{"name":"Baru"}`, 201)
	expectAs(t, h, staff, "PUT", "/categories/1", `{"name":"Ganti"}`, 200)
	expectAs(t, h, staff, "DELETE", "/categories/1", "", 204)
	expectAs(t, h, staff, "POST", "/customers", `{"name":"X"}`, 201)
	expectAs(t, h, staff, "PUT", "/customers/1", `{"name":"Y"}`, 200)
	expectAs(t, h, staff, "DELETE", "/customers/1", "", 204)
	expectAs(t, h, staff, "PUT", "/orders/1/status", `{"status":"diproses"}`, 404)

	// Staff tidak bisa menambah admin, menghapus user, atau menaikkan role-nya sendiri.
	expectAs(t, h, staff, "POST", "/users", `{"name":"C","email":"c@toko.id","password":"rahasia123","role":"admin"}`, 403)
	expectAs(t, h, staff, "DELETE", "/users/1", "", 403)
	// Alamat yang diputar-putar juga tidak lolos: server mengalihkannya ke alamat asli, yang terkunci.
	for _, path := range []string{"//users/1", "/books/../users/1", "/%75sers/1", "/books/%2e%2e/users/1", "/users/1/", "/USERS/1"} {
		if code, _ := doAs(t, h, staff, "DELETE", path, ""); code < 300 {
			t.Errorf("staff menghapus user lewat %s: %d", path, code)
		}
	}
	expectAs(t, h, admin, "GET", "/users/1", "", 200)
	expectAs(t, h, staff, "PUT", "/users/2", `{"name":"Budi","email":"budi@toko.id","role":"admin"}`, 403)

	expectAs(t, h, admin, "POST", "/books", buku, 201)
	expectAs(t, h, admin, "PUT", "/books/1", buku, 200)
	expectAs(t, h, admin, "DELETE", "/books/1", "", 204)

	expect(t, h, "POST", "/users", `{"name":"Eko","email":"eko@toko.id","password":"rahasia123","role":"admin"}`, 201)
	// Role dibaca dari database, jadi penurunan role berlaku tanpa login ulang.
	expect(t, h, "PUT", "/users/1", `{"name":"Andi","email":"andi@toko.id","role":"staff"}`, 200)
	expectAs(t, h, admin, "POST", "/users", budi, 403)
}

// checkToken adalah satu-satunya penjaga API, jadi setiap route yang tidak terbuka harus menolak
// request tanpa token yang sah. Daftar route-nya dari openapi.json, jadi endpoint baru ikut dicek.
func TestLoginRequired(t *testing.T) {
	_, db := setup(t)
	t.Setenv("ALLOW_RESET", "true")
	api := newAPI(db)

	public := map[string]bool{
		"GET /health": true, "POST /auth/register": true, "POST /auth/login": true, "GET /covers/{file}": true,
		"GET /store/books": true, "GET /store/books/{id}": true, "GET /store/categories": true,
		"POST /store/auth/register": true, "POST /store/auth/login": true,
	}
	routes := specRoutes(t)
	routes["GET /tidak-ada"] = true
	for route := range routes {
		method, path, _ := strings.Cut(route, " ")
		path = strings.NewReplacer("{id}", "1", "{file}", "x.png").Replace(path)
		for _, header := range []string{"", "Basic eDp5", "Bearer x", "Bearer ", "bearer x", "BEARER  x.y.z"} {
			req := httptest.NewRequest(method, path, strings.NewReader("{}"))
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			rec := httptest.NewRecorder()
			api.ServeHTTP(rec, req)
			wrongLogin := strings.Contains(rec.Body.String(), "belum login") || strings.Contains(rec.Body.String(), "token tidak valid")
			if public[route] == wrongLogin || (!public[route] && rec.Code != 401) {
				t.Errorf("%s dengan %q: status %d, body %s", route, header, rec.Code, rec.Body)
			}
		}
	}

	for _, path := range []string{"/docs", "/swagger/", "/swagger/openapi.json"} {
		expect(t, api, "GET", path, "", 200)
	}
	// Alamat yang menyamar sebagai alamat terbuka hanya dialihkan ke alamat aslinya, yang tetap dikunci.
	for _, path := range []string{"/store/../users", "/covers/../users", "/swagger/%2e%2e/users", "/store//../users"} {
		if code, body := do(t, api, "GET", path, ""); code == 200 || strings.Contains(body, "email") {
			t.Errorf("GET %s: status %d, body %s", path, code, body)
		}
	}
	if code, _ := do(t, api, "DELETE", "/store/../users/1", ""); code/100 == 2 {
		t.Errorf("DELETE lewat /store/..: status %d", code)
	}
}

func TestRegisterLimit(t *testing.T) {
	h, db := setup(t)
	_, err := db.Exec(context.Background(), `INSERT INTO users (name, email, password_hash, role)
		SELECT 'X', 'x' || n || '@toko.id', 'x', 'staff' FROM generate_series(1, 100) n`)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, h, "POST", "/auth/register", fitri, 429)
	expect(t, h, "DELETE", "/users/1", "", 204)
	expect(t, h, "POST", "/auth/register", fitri, 201)
}

// Di server, user contoh tidak boleh memakai password yang tertulis di repo, juga setelah reset.
func TestSeedPassword(t *testing.T) {
	if strings.Count(seedSQL, seedPasswordHash) != 6 {
		t.Fatal("seedPasswordHash tidak sama dengan hash di seed.sql")
	}
	h, db := setup(t)
	ctx := context.Background()
	stored := func() (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT COUNT(*) FROM users WHERE password_hash = $1", seedPasswordHash).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	t.Setenv("ALLOW_RESET", "true")
	h = asAdmin(db)

	t.Setenv("SEED_PASSWORD", "") // laptop: password contoh tetap dipakai
	expect(t, h, "POST", "/reset", "", 200)
	if n := stored(); n != 5 {
		t.Fatalf("user contoh = %d, want 5", n)
	}

	t.Setenv("SEED_PASSWORD", "pendek")
	if err := replaceSeedPassword(ctx, db); err == nil {
		t.Error("SEED_PASSWORD pendek diterima")
	}

	// Saat aplikasi mulai: hanya password contoh yang diganti.
	expect(t, h, "PUT", "/users/2", `{"name":"Budi","email":"budi@toko.id","role":"staff","password":"password-budi"}`, 200)
	t.Setenv("SEED_PASSWORD", "password-server-uji")
	if err := replaceSeedPassword(ctx, db); err != nil {
		t.Fatal(err)
	}
	expect(t, h, "POST", "/auth/login", `{"email":"andi@toko.id","password":"rahasia123"}`, 401)
	login(t, h, "budi@toko.id", "password-budi")
	admin := login(t, h, "andi@toko.id", "password-server-uji")

	// Setelah reset pun password contoh tidak kembali.
	expectAs(t, h, admin, "POST", "/reset", "", 200)
	if n := stored(); n != 0 {
		t.Errorf("password contoh kembali setelah reset: %d user", n)
	}
	login(t, h, "eko@toko.id", "password-server-uji")
	expect(t, h, "POST", "/store/auth/login", `{"email":"siti@mail.com","password":"rahasia123"}`, 401)
	expect(t, h, "POST", "/store/auth/login", `{"email":"siti@mail.com","password":"password-server-uji"}`, 200)
}

func TestResetRoles(t *testing.T) {
	_, db := setup(t)
	t.Setenv("ALLOW_RESET", "true")
	h := asAdmin(db)
	expect(t, h, "POST", "/users", budi, 201)
	staff := login(t, h, "budi@toko.id", "rahasia123")
	expectAs(t, h, staff, "GET", "/reset", "", 403)
	expectAs(t, h, staff, "POST", "/reset", "", 403)
	expect(t, h, "GET", "/reset", "", 200)
}

func TestTokenEnds(t *testing.T) {
	h, db := setup(t)
	expect(t, h, "POST", "/users", budi, 201)

	// Logout mematikan token di server.
	token := login(t, h, "budi@toko.id", "rahasia123")
	expectAs(t, h, token, "POST", "/auth/logout", "", 204)
	expectAs(t, h, token, "GET", "/auth/me", "", 401)

	// Mengubah nama tidak mematikan token, mengganti password iya.
	token = login(t, h, "budi@toko.id", "rahasia123")
	expect(t, h, "PUT", "/users/1", `{"name":"Budi S","email":"budi@toko.id","role":"staff"}`, 200)
	expectAs(t, h, token, "GET", "/auth/me", "", 200)
	expect(t, h, "PUT", "/users/1", `{"name":"Budi","email":"budi@toko.id","role":"staff","password":"passwordbaru"}`, 200)
	expectAs(t, h, token, "GET", "/auth/me", "", 401)

	// Data direset: user lain bisa memakai id yang sama, token lama tidak boleh ikut berlaku.
	token = login(t, h, "budi@toko.id", "passwordbaru")
	db.Exec(context.Background(), "UPDATE users SET created_at = now() + interval '1 minute'")
	expectAs(t, h, token, "GET", "/auth/me", "", 401)

	// User dihapus.
	db.Exec(context.Background(), "UPDATE users SET created_at = now() - interval '1 minute'")
	expectAs(t, h, token, "GET", "/auth/me", "", 200)
	expect(t, h, "DELETE", "/users/1", "", 204)
	expectAs(t, h, token, "GET", "/auth/me", "", 401)
}

func TestLoginWrongAndLocked(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/users", budi, 201)
	expect(t, h, "POST", "/auth/login", `{"email":"","password":"x"}`, 400)
	expect(t, h, "POST", "/auth/login", `{"email":"budi@toko.id"}`, 400)

	unknown := expect(t, h, "POST", "/auth/login", `{"email":"tidak@ada.id","password":"rahasia123"}`, 401)
	wrong := expect(t, h, "POST", "/auth/login", `{"email":"budi@toko.id","password":"salah"}`, 401)
	if unknown != wrong {
		t.Errorf("respons membocorkan email yang terdaftar: %s vs %s", unknown, wrong)
	}

	// Login berhasil menghapus hitungan gagal.
	login(t, h, "budi@toko.id", "rahasia123")
	for range maxLoginFails {
		expect(t, h, "POST", "/auth/login", `{"email":"budi@toko.id","password":"salah"}`, 401)
	}
	// Terkunci: password benar pun ditolak. Email lain tidak terpengaruh.
	expect(t, h, "POST", "/auth/login", `{"email":"budi@toko.id","password":"rahasia123"}`, 429)
	expect(t, h, "POST", "/auth/login", `{"email":"tidak@ada.id","password":"x"}`, 401)
}

func TestToken(t *testing.T) {
	secret, now := []byte("kunci-satu"), time.Unix(1_800_000_000, 0)
	want := Claims{UserID: 7, Version: 2, IssuedAt: now.Unix(), Expires: now.Add(time.Hour).Unix()}
	token, err := signToken(secret, want)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := parseToken(secret, token, now); err != nil || got != want {
		t.Fatalf("parseToken = %+v, %v", got, err)
	}

	p := strings.Split(token, ".")
	b64 := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	otherUser := b64(`{"uid":1,"ver":0,"iat":1800000000,"exp":1900000000}`)
	for name, bad := range map[string]string{
		"kosong":            "",
		"bukan token":       "abc",
		"isi diubah":        p[0] + "." + otherUser + "." + p[2],
		"tanpa tandatangan": p[0] + "." + p[1] + ".",
		"alg none":          b64(`{"alg":"none","typ":"JWT"}`) + "." + otherUser + ".",
		"empat bagian":      token + ".x",
	} {
		if _, err := parseToken(secret, bad, now); err == nil {
			t.Errorf("token %s diterima", name)
		}
	}
	if _, err := parseToken([]byte("kunci-dua"), token, now); err == nil {
		t.Error("token dengan kunci lain diterima")
	}
	if _, err := parseToken(secret, token, now.Add(time.Hour)); err == nil {
		t.Error("token kedaluwarsa diterima")
	}
}

func TestJWTSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "terlalu-pendek")
	if _, err := loadJWTSecret(); err == nil {
		t.Error("JWT_SECRET pendek diterima")
	}
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))
	if s, err := loadJWTSecret(); err != nil || string(s) != strings.Repeat("a", 32) {
		t.Errorf("JWT_SECRET = %q, %v", s, err)
	}
	t.Setenv("JWT_SECRET", "")
	a, _ := loadJWTSecret()
	if b, _ := loadJWTSecret(); len(a) < 32 || string(a) == string(b) {
		t.Error("kunci acak harus panjang dan selalu beda")
	}
}
