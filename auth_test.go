package main

// Test alur akun staf: daftar, disetujui, login dengan token, logout.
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
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s %s: status = %d, want %d, body %s", method, path, rec.Code, want, rec.Body)
	}
	return rec.Body.String()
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

func TestRegisterApproveLogin(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/users", andi, 201)

	// Mendaftar: selalu staff dan pending, email dikecilkan, password tidak bocor.
	body := expect(t, h, "POST", "/auth/register", fitri, 201)
	u := decode[User](t, body)
	if u.Role != "staff" || u.Status != "pending" || u.Email != "fitri@toko.id" || strings.Contains(body, "password") {
		t.Errorf("register = %s", body)
	}
	expect(t, h, "POST", "/auth/register", fitri, 409)

	// Belum disetujui: password benar pun belum bisa masuk.
	expect(t, h, "POST", "/auth/login", `{"email":"fitri@toko.id","password":"rahasia123"}`, 403)

	pending := decode[List[User]](t, expect(t, h, "GET", "/users?status=pending", "", 200))
	if pending.Meta.Total != 1 || len(pending.Data) != 1 || pending.Data[0].ID != u.ID {
		t.Errorf("pending = %+v", pending)
	}
	expect(t, h, "GET", "/users?status=lain", "", 400)

	// Menyetujui: harus login, dan harus admin.
	approve := fmt.Sprintf("/users/%d/approve", u.ID)
	expect(t, h, "POST", approve, "", 401)
	admin := login(t, h, "andi@toko.id", "rahasia123")
	expectAs(t, h, admin, "POST", "/users/99999/approve", "", 404)
	expectAs(t, h, admin, "POST", "/users/abc/approve", "", 400)
	expectAs(t, h, admin, "POST", approve, "", 200)

	staff := login(t, h, " FITRI@toko.id ", "rahasia123")
	me := decode[User](t, expectAs(t, h, staff, "GET", "/auth/me", "", 200))
	if me.ID != u.ID || me.Status != "active" {
		t.Errorf("me = %+v", me)
	}
	expectAs(t, h, staff, "POST", approve, "", 403)
}

func TestRegisterCannotChooseRole(t *testing.T) {
	h, _ := setup(t)
	u := decode[User](t, expect(t, h, "POST", "/auth/register",
		`{"name":"X","email":"x@toko.id","password":"rahasia123","role":"admin","status":"active"}`, 201))
	if u.Role != "staff" || u.Status != "pending" {
		t.Errorf("pendaftar bisa memilih role atau status: %+v", u)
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

// Hak akses request yang membawa token: staff hanya membaca, admin boleh semua.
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
	expectAs(t, h, staff, "POST", "/books", buku, 403)
	expectAs(t, h, staff, "PUT", "/books/1", buku, 403)
	expectAs(t, h, staff, "DELETE", "/books/1", "", 403)
	expectAs(t, h, staff, "POST", "/customers", `{"name":"X"}`, 403)
	// Staff tidak bisa menaikkan role-nya sendiri.
	expectAs(t, h, staff, "PUT", "/users/2", `{"name":"Budi","email":"budi@toko.id","role":"admin"}`, 403)

	expectAs(t, h, admin, "POST", "/books", buku, 201)
	expectAs(t, h, admin, "PUT", "/books/1", buku, 200)
	expectAs(t, h, admin, "DELETE", "/books/1", "", 204)

	// Role dibaca dari database, jadi penurunan role berlaku tanpa login ulang.
	expect(t, h, "PUT", "/users/1", `{"name":"Andi","email":"andi@toko.id","role":"staff"}`, 200)
	expectAs(t, h, admin, "POST", "/books", buku, 403)
}

// Caddy melepas basic auth untuk "Authorization: Bearer ...", jadi request seperti itu tidak boleh
// lolos tanpa token yang sah, di endpoint mana pun.
func TestBadTokenNeverPasses(t *testing.T) {
	h, _ := setup(t)
	for _, values := range [][]string{
		{"Bearer x"}, {"Bearer "}, {"bearer x"}, {"BEARER  x.y.z"},
		{"Basic eDp5", "Bearer x"}, {"Bearer x", "Basic eDp5"},
	} {
		for _, path := range []string{"/books", "/users", "/health", "/docs", "/tidak-ada"} {
			req := httptest.NewRequest("GET", path, nil)
			req.Header["Authorization"] = values
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != 401 {
				t.Errorf("%q %s: status %d, want 401", values, path, rec.Code)
			}
		}
	}
	// Basic auth milik Caddy diteruskan seperti biasa.
	req := httptest.NewRequest("GET", "/books", nil)
	req.Header.Set("Authorization", "Basic eDp5")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("basic auth: status %d, want 200", rec.Code)
	}
}

func TestTokenEnds(t *testing.T) {
	h, db := setup(t)
	expect(t, h, "POST", "/users", budi, 201)

	// Logout mematikan token di server.
	token := login(t, h, "budi@toko.id", "rahasia123")
	expectAs(t, h, token, "POST", "/auth/logout", "", 204)
	expectAs(t, h, token, "GET", "/auth/me", "", 401)
	expect(t, h, "POST", "/auth/logout", "", 401)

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
	expect(t, h, "GET", "/auth/me", "", 401)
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
