package main

// Test akun pembeli. Butuh TEST_DATABASE_URL seperti api_test.go.

import (
	"context"
	"strings"
	"testing"
)

const nina = `{"name":"Nina","email":" Nina@Mail.com ","password":"rahasia123","phone":"0812-3456-7890","address":"Bandung"}`

func TestAccountFlow(t *testing.T) {
	_, db := setup(t)
	api := newAPI(db)

	// Daftar langsung login. Password tidak pernah ikut dibalas.
	body := expect(t, api, "POST", "/store/auth/register", nina, 201)
	res := decode[AccountResult](t, body)
	if res.Customer.Email != "nina@mail.com" || res.Customer.Address != "Bandung" || strings.Contains(body, "password") {
		t.Errorf("register = %s", body)
	}
	me := decode[Account](t, expectAs(t, api, res.Token, "GET", "/store/me", "", 200))
	if me.ID != res.Customer.ID || me.Name != "Nina" {
		t.Errorf("me = %+v", me)
	}

	// Mengubah profil. Email tidak bisa diubah dari sini.
	me = decode[Account](t, expectAs(t, api, res.Token, "PUT", "/store/me",
		`{"name":" Nina P ","phone":"+62 812 3456 7890","address":"Jl. Braga No. 1\nBandung","email":"lain@mail.com"}`, 200))
	if me.Name != "Nina P" || me.Email != "nina@mail.com" || me.Address != "Jl. Braga No. 1\nBandung" {
		t.Errorf("profil = %+v", me)
	}
	for _, bad := range []string{
		`{"name":""}`, `{"name":"N","phone":"abc12345"}`, `{"name":"N","phone":"123"}`, `{"name":"N","phone":"+1234567890123456"}`,
		`{"name":"` + strings.Repeat("a", 101) + `"}`, `{"name":"N","address":"` + strings.Repeat("a", 501) + `"}`, `{rusak`,
	} {
		expectAs(t, api, res.Token, "PUT", "/store/me", bad, 400)
	}

	// Login dari perangkat lain, lalu logout mematikan semua token.
	login := decode[AccountResult](t, expect(t, api, "POST", "/store/auth/login", `{"email":"NINA@mail.com","password":"rahasia123"}`, 200))
	expectAs(t, api, login.Token, "POST", "/store/auth/logout", "", 204)
	expectAs(t, api, login.Token, "GET", "/store/me", "", 401)
	expectAs(t, api, res.Token, "GET", "/store/me", "", 401)

	// Ganti password: token lama hangus, token dari balasannya berlaku.
	old := decode[AccountResult](t, expect(t, api, "POST", "/store/auth/login", `{"email":"nina@mail.com","password":"rahasia123"}`, 200)).Token
	expectAs(t, api, old, "PUT", "/store/me/password", `{"new_password":"passwordbaru"}`, 400)
	expectAs(t, api, old, "PUT", "/store/me/password", `{"current_password":"rahasia123","new_password":"pendek"}`, 400)
	expectAs(t, api, old, "PUT", "/store/me/password", `{"current_password":"salah","new_password":"passwordbaru"}`, 403)
	changed := decode[AccountResult](t, expectAs(t, api, old, "PUT", "/store/me/password",
		`{"current_password":"rahasia123","new_password":"passwordbaru"}`, 200))
	expectAs(t, api, old, "GET", "/store/me", "", 401)
	expectAs(t, api, changed.Token, "GET", "/store/me", "", 200)
	expect(t, api, "POST", "/store/auth/login", `{"email":"nina@mail.com","password":"rahasia123"}`, 401)

	// Akun dihapus staf.
	expect(t, asAdmin(db), "DELETE", "/customers/1", "", 204)
	expectAs(t, api, changed.Token, "GET", "/store/me", "", 401)
}

func TestAccountRegisterRules(t *testing.T) {
	h, db := setup(t)
	api := newAPI(db)
	for _, bad := range []string{
		`{"name":"","email":"a@b.c","password":"rahasia123"}`, `{"name":"A","email":"bukan","password":"rahasia123"}`,
		`{"name":"A","email":"a@b.c"}`, `{"name":"A","email":"a@b.c","password":"123"}`, `{rusak`,
		`{"name":"A","email":"` + strings.Repeat("a", 260) + `@b.c","password":"rahasia123"}`,
	} {
		expect(t, api, "POST", "/store/auth/register", bad, 400)
	}

	// Email yang sudah dicatat staf tidak bisa diambil alih, apa pun huruf besar kecilnya.
	expect(t, h, "POST", "/customers", `{"name":"Nina","email":"NINA@mail.com","address":"rahasia"}`, 201)
	expect(t, api, "POST", "/store/auth/register", nina, 409)
	expect(t, api, "POST", "/store/auth/login", `{"email":"nina@mail.com","password":"rahasia123"}`, 401)
	expect(t, h, "PUT", "/customers/1", `{"name":"Nina","email":""}`, 200)
	expect(t, api, "POST", "/store/auth/register", nina, 201)
	expect(t, api, "POST", "/store/auth/register", nina, 409)

	// Staf melihat siapa yang punya akun, dan tidak bisa merusak email akunnya.
	list := decode[List[Customer]](t, expect(t, h, "GET", "/customers", "", 200))
	if len(list.Data) != 2 || list.Data[0].HasAccount || !list.Data[1].HasAccount {
		t.Errorf("customers = %+v", list.Data)
	}
	expect(t, h, "PUT", "/customers/2", `{"name":"Nina","email":""}`, 400)
	other := `{"name":"Oki","email":"oki@mail.com","password":"rahasia123"}`
	expect(t, api, "POST", "/store/auth/register", other, 201)
	expect(t, h, "PUT", "/customers/3", `{"name":"Oki","email":"Nina@mail.com"}`, 409)
	expect(t, h, "PUT", "/customers/3", `{"name":"Oki","email":"Oki2@mail.com"}`, 200)
	expect(t, api, "POST", "/store/auth/login", `{"email":"oki2@mail.com","password":"rahasia123"}`, 200)

	_, err := db.Exec(context.Background(), `INSERT INTO customers (name, email, password_hash)
		SELECT 'X', 'x' || n || '@mail.com', 'x' FROM generate_series(1, 100) n`)
	if err != nil {
		t.Fatal(err)
	}
	expect(t, api, "POST", "/store/auth/register", `{"name":"P","email":"p@mail.com","password":"rahasia123"}`, 429)
}

// Staf dan pembeli sama-sama punya id 1 di sini. Token yang satu tidak boleh berlaku untuk yang lain.
func TestTokensAreSeparate(t *testing.T) {
	h, db := setup(t)
	api := newAPI(db)
	expect(t, h, "POST", "/users", andi, 201)
	staff := login(t, api, "andi@toko.id", "rahasia123")
	buyer := decode[AccountResult](t, expect(t, api, "POST", "/store/auth/register", nina, 201)).Token

	for _, path := range []string{"/books", "/users", "/customers", "/customers/1", "/auth/me", "/reset"} {
		expectAs(t, api, buyer, "GET", path, "", 401)
	}
	expectAs(t, api, buyer, "DELETE", "/users/1", "", 401)
	expectAs(t, api, buyer, "POST", "/auth/logout", "", 401)
	expectAs(t, api, staff, "GET", "/store/me", "", 401)
	expectAs(t, api, staff, "PUT", "/store/me", `{"name":"X"}`, 401)
	expectAs(t, api, staff, "POST", "/store/auth/logout", "", 401)
	expectAs(t, api, staff, "GET", "/users", "", 200)
	expectAs(t, api, buyer, "GET", "/store/me", "", 200)

	// Akun staf tidak bisa login di toko, dan sebaliknya.
	expect(t, api, "POST", "/store/auth/login", `{"email":"andi@toko.id","password":"rahasia123"}`, 401)
	expect(t, api, "POST", "/auth/login", `{"email":"nina@mail.com","password":"rahasia123"}`, 401)
}

func TestAccountLocked(t *testing.T) {
	_, db := setup(t)
	api := newAPI(db)
	token := decode[AccountResult](t, expect(t, api, "POST", "/store/auth/register", nina, 201)).Token
	for i := range maxLoginFails {
		if i%2 == 0 {
			expect(t, api, "POST", "/store/auth/login", `{"email":"nina@mail.com","password":"salah"}`, 401)
		} else {
			expectAs(t, api, token, "PUT", "/store/me/password", `{"current_password":"salah","new_password":"passwordbaru"}`, 403)
		}
	}
	expect(t, api, "POST", "/store/auth/login", `{"email":"nina@mail.com","password":"rahasia123"}`, 429)
	expectAs(t, api, token, "PUT", "/store/me/password", `{"current_password":"rahasia123","new_password":"passwordbaru"}`, 429)
}
