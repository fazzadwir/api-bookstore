package main

// Test endpoint dengan database Postgres asli.
//
// Jalankan:
//   createdb bookstore_test
//   psql bookstore_test -f schema.sql
//   TEST_DATABASE_URL=postgres://localhost:5432/bookstore_test go test ./...
//
// Tanpa TEST_DATABASE_URL, test di file ini di-skip.
// PERINGATAN: test mengosongkan semua tabel. Jangan arahkan ke database berisi data asli.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// setup membuat handler + DB kosong untuk satu test.
func setup(t *testing.T) (http.Handler, *pgxpool.Pool) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL kosong, test database di-skip")
	}
	db, err := pgxpool.New(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)

	_, err = db.Exec(context.Background(), "TRUNCATE users, books, categories, customers, orders, order_items RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("COVER_DIR", t.TempDir()) // cover hasil upload test ikut terhapus
	return asAdmin(db), db
}

var testSecret = []byte("rahasia-khusus-test-minimal-32-karakter")

// newAPI adalah handler yang sama dengan server asli: tanpa token dibalas 401.
func newAPI(db *pgxpool.Pool) http.Handler {
	return checkToken(db, testSecret, newMux(db, testSecret))
}

// asAdmin menjalankan request tanpa token sebagai admin, supaya test CRUD tidak perlu login dulu.
// Request yang membawa token tetap dicek seperti biasa. Test hak akses memakai newAPI.
func asAdmin(db *pgxpool.Pool) http.Handler {
	mux := newMux(db, testSecret)
	real := checkToken(db, testSecret, mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			real.ServeHTTP(w, r)
			return
		}
		mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, User{Role: "admin"})))
	})
}

// do mengirim request ke handler dan mengembalikan status + body.
func do(t testing.TB, h http.Handler, method, path, body string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	checkContract(t, method, path, rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	return rec.Code, rec.Body.String()
}

// expect gagal bila status tidak sesuai.
func expect(t *testing.T, h http.Handler, method, path, body string, want int) string {
	t.Helper()
	got, resp := do(t, h, method, path, body)
	if got != want {
		t.Fatalf("%s %s: status %d, want %d. body: %s", method, path, got, want, resp)
	}
	return resp
}

func decode[T any](t *testing.T, s string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("response bukan JSON valid: %v. body: %s", err, s)
	}
	return v
}

// ---------- api-conventions ----------

func TestHealth(t *testing.T) {
	h, _ := setup(t)
	body := expect(t, h, "GET", "/health", "", 200)
	if decode[map[string]string](t, body)["status"] != "ok" {
		t.Errorf("body = %s", body)
	}
}

func TestConventions(t *testing.T) {
	h, _ := setup(t)

	// Content-Type JSON
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/books", nil))
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}

	// Format error + id tidak valid + tidak ditemukan
	body := expect(t, h, "GET", "/books/abc", "", 400)
	if decode[map[string]string](t, body)["error"] == "" {
		t.Errorf("error body tanpa field error: %s", body)
	}
	body = expect(t, h, "GET", "/books/99999", "", 404)
	if decode[map[string]string](t, body)["error"] != "book not found" {
		t.Errorf("body = %s", body)
	}

	// JSON rusak
	expect(t, h, "POST", "/books", `{"title": `, 400)

	// Query pagination tidak valid
	expect(t, h, "GET", "/books?page=abc", "", 400)
	expect(t, h, "GET", "/books?page=0", "", 400)
}

func TestPagination(t *testing.T) {
	h, _ := setup(t)
	for i := 1; i <= 15; i++ {
		expect(t, h, "POST", "/books", fmt.Sprintf(`{"title":"Buku %d","author":"A","price":1000,"stock":1}`, i), 201)
	}

	first := decode[List[Book]](t, expect(t, h, "GET", "/books", "", 200))
	if len(first.Data) != 10 || first.Meta.Page != 1 || first.Meta.Limit != 10 || first.Meta.Total != 15 {
		t.Errorf("halaman default: %d item, meta %+v", len(first.Data), first.Meta)
	}
	if first.Data[0].ID != 1 {
		t.Errorf("urutan harus id naik, item pertama id=%d", first.Data[0].ID)
	}

	second := decode[List[Book]](t, expect(t, h, "GET", "/books?page=2&limit=10", "", 200))
	if len(second.Data) != 5 || second.Meta.Total != 15 {
		t.Errorf("halaman 2: %d item, meta %+v", len(second.Data), second.Meta)
	}

	big := decode[List[Book]](t, expect(t, h, "GET", "/books?limit=1000", "", 200))
	if big.Meta.Limit != 100 {
		t.Errorf("limit = %d, want 100", big.Meta.Limit)
	}

	empty := expect(t, h, "GET", "/books?page=99", "", 200)
	if !strings.Contains(empty, `"data":[]`) {
		t.Errorf("halaman kosong harus data: [], body = %s", empty)
	}
}

// ---------- reset ----------

func TestResetDisabledByDefault(t *testing.T) {
	t.Setenv("ALLOW_RESET", "")
	h, _ := setup(t)
	expect(t, h, "POST", "/reset", "", 404)
	expect(t, h, "GET", "/reset", "", 404) // tombol di /docs ikut tersembunyi
}

func TestReset(t *testing.T) {
	t.Setenv("ALLOW_RESET", "true")
	h, _ := setup(t)

	// Data acak dari "orang yang mencoba-coba".
	expect(t, h, "POST", "/books", `{"title":"Coba","author":"A","price":1,"stock":1}`, 201)
	expect(t, h, "POST", "/users", budi, 201)

	expect(t, h, "GET", "/reset", "", 200) // tombol di /docs ditampilkan
	expect(t, h, "POST", "/reset", "", 200)
	expect(t, h, "POST", "/reset", "", 200) // bisa diulang

	for path, want := range map[string]int{"/books": 20, "/customers": 12, "/users": 5} {
		list := decode[List[map[string]any]](t, expect(t, h, "GET", path, "", 200))
		if list.Meta.Total != want {
			t.Errorf("%s total = %d, want %d", path, list.Meta.Total, want)
		}
		if list.Data[0]["id"] != float64(1) {
			t.Errorf("%s: id tidak mulai dari 1, got %v", path, list.Data[0]["id"])
		}
	}

	// Pesanan contoh lengkap, dan totalnya sama dengan jumlah isinya.
	orders := decode[List[Order]](t, expect(t, h, "GET", "/orders", "", 200))
	if orders.Meta.Total != 6 || orders.Data[0].ID != 6 {
		t.Errorf("orders = %+v", orders)
	}
	for _, o := range orders.Data {
		sum := int64(0)
		for _, i := range o.Items {
			sum += i.Price * int64(i.Quantity)
		}
		if sum != o.Total {
			t.Errorf("pesanan %d: total %d, isinya %d", o.ID, o.Total, sum)
		}
	}
}

// ---------- book-catalog ----------

func TestBooksCRUD(t *testing.T) {
	h, _ := setup(t)

	created := decode[Book](t, expect(t, h, "POST", "/books",
		`{"title":"Laskar Pelangi","author":"Andrea Hirata","price":85000,"stock":10}`, 201))
	if created.ID != 1 || created.Price != 85000 || created.Title != "Laskar Pelangi" {
		t.Errorf("created = %+v", created)
	}

	got := decode[Book](t, expect(t, h, "GET", "/books/1", "", 200))
	if got.Author != "Andrea Hirata" {
		t.Errorf("get = %+v", got)
	}

	expect(t, h, "PUT", "/books/1", `{"title":"Laskar Pelangi","author":"Andrea Hirata","price":85000,"stock":25}`, 200)
	got = decode[Book](t, expect(t, h, "GET", "/books/1", "", 200))
	if got.Stock != 25 {
		t.Errorf("stock setelah update = %d, want 25", got.Stock)
	}

	expect(t, h, "PUT", "/books/99999", `{"title":"X","author":"Y","price":0,"stock":0}`, 404)
	expect(t, h, "DELETE", "/books/1", "", 204)
	expect(t, h, "GET", "/books/1", "", 404)
	expect(t, h, "DELETE", "/books/99999", "", 404)
}

func TestBooksValidation(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/books", `{"title":"","author":"A","price":1,"stock":1}`, 400)
	expect(t, h, "POST", "/books", `{"title":"T","author":"","price":1,"stock":1}`, 400)
	expect(t, h, "POST", "/books", `{"title":"T","author":"A","price":-1,"stock":1}`, 400)
	expect(t, h, "POST", "/books", `{"title":"T","author":"A","price":1,"stock":-1}`, 400)
	expect(t, h, "POST", "/books", `{"title":"T","author":"A","price":1,"stock":0}`, 201) // stok 0 boleh
}

// ---------- customer-management ----------

func TestCustomersCRUD(t *testing.T) {
	h, _ := setup(t)

	minimal := decode[Customer](t, expect(t, h, "POST", "/customers", `{"name":"Siti"}`, 201))
	if minimal.Email != "" || minimal.Phone != "" || minimal.Address != "" {
		t.Errorf("kontak kosong harus \"\", got %+v", minimal)
	}

	full := decode[Customer](t, expect(t, h, "POST", "/customers",
		`{"name":"Siti","email":"siti@mail.com","phone":"08123456789","address":"Bandung"}`, 201))
	if full.ID != 2 || full.Address != "Bandung" {
		t.Errorf("created = %+v", full)
	}

	expect(t, h, "PUT", "/customers/2", `{"name":"Siti","address":"Jakarta"}`, 200)
	got := decode[Customer](t, expect(t, h, "GET", "/customers/2", "", 200))
	if got.Address != "Jakarta" {
		t.Errorf("address = %q, want Jakarta", got.Address)
	}

	expect(t, h, "GET", "/customers/99999", "", 404)
	expect(t, h, "PUT", "/customers/99999", `{"name":"X"}`, 404)
	expect(t, h, "DELETE", "/customers/1", "", 204)
	expect(t, h, "DELETE", "/customers/1", "", 404)

	list := decode[List[Customer]](t, expect(t, h, "GET", "/customers", "", 200))
	if list.Meta.Total != 1 {
		t.Errorf("total = %d, want 1", list.Meta.Total)
	}
}

func TestCustomersValidation(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/customers", `{"name":""}`, 400)
	expect(t, h, "POST", "/customers", `{"name":"Siti","email":"siti"}`, 400)
	// email customer tidak wajib unik
	expect(t, h, "POST", "/customers", `{"name":"A","email":"sama@mail.com"}`, 201)
	expect(t, h, "POST", "/customers", `{"name":"B","email":"sama@mail.com"}`, 201)
}

// ---------- user-management ----------

const budi = `{"name":"Budi","email":"budi@toko.id","password":"rahasia123","role":"staff"}`

func TestUsersCRUD(t *testing.T) {
	h, db := setup(t)

	created := decode[User](t, expect(t, h, "POST", "/users", budi, 201))
	if created.ID != 1 || created.Role != "staff" || created.Email != "budi@toko.id" {
		t.Errorf("created = %+v", created)
	}

	expect(t, h, "GET", "/users/1", "", 200)
	expect(t, h, "GET", "/users/99999", "", 404)

	// Update tanpa password: hash lama tetap.
	var before, after string
	db.QueryRow(context.Background(), "SELECT password_hash FROM users WHERE id = 1").Scan(&before)
	expect(t, h, "PUT", "/users/1", `{"name":"Budi S","email":"budi@toko.id","role":"admin"}`, 200)
	db.QueryRow(context.Background(), "SELECT password_hash FROM users WHERE id = 1").Scan(&after)
	if before != after {
		t.Error("password berubah padahal tidak dikirim saat update")
	}

	// Update dengan password: hash berubah.
	expect(t, h, "PUT", "/users/1", `{"name":"Budi S","email":"budi@toko.id","role":"admin","password":"passwordbaru"}`, 200)
	db.QueryRow(context.Background(), "SELECT password_hash FROM users WHERE id = 1").Scan(&after)
	if before == after {
		t.Error("password tidak berubah padahal dikirim saat update")
	}

	expect(t, h, "PUT", "/users/99999", `{"name":"X","email":"x@y.z","role":"staff"}`, 404)
	expect(t, h, "POST", "/users", andi, 201) // admin terakhir tidak bisa dihapus
	expect(t, h, "DELETE", "/users/1", "", 204)
	expect(t, h, "GET", "/users/1", "", 404)
}

func TestUsersValidation(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/users", `{"name":"","email":"a@b.c","password":"rahasia123","role":"staff"}`, 400)
	expect(t, h, "POST", "/users", `{"name":"A","email":"bukan-email","password":"rahasia123","role":"staff"}`, 400)
	expect(t, h, "POST", "/users", `{"name":"A","email":"a@b.c","password":"123","role":"staff"}`, 400)
	expect(t, h, "POST", "/users", `{"name":"A","email":"a@b.c","password":"rahasia123","role":"superuser"}`, 400)
	expect(t, h, "POST", "/users", `{"name":"A","email":"a@b.c","role":"staff"}`, 400) // password wajib saat create
}

func TestUsersDuplicateEmail(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/users", budi, 201)
	expect(t, h, "POST", "/users", budi, 409)

	// Catatan: INSERT yang gagal tetap memakai nomor dari sequence, jadi id Ani bukan 2.
	// Selalu pakai id dari response, jangan menebak.
	ani := decode[User](t, expect(t, h, "POST", "/users", `{"name":"Ani","email":"ani@toko.id","password":"rahasia123","role":"staff"}`, 201))
	expect(t, h, "PUT", fmt.Sprintf("/users/%d", ani.ID), `{"name":"Ani","email":"budi@toko.id","role":"staff"}`, 409)
}

func TestUsersNeverLeakPassword(t *testing.T) {
	h, db := setup(t)

	bodies := []string{
		expect(t, h, "POST", "/users", budi, 201),
		expect(t, h, "GET", "/users/1", "", 200),
		expect(t, h, "GET", "/users", "", 200),
		expect(t, h, "PUT", "/users/1", `{"name":"Budi","email":"budi@toko.id","role":"staff","password":"passwordbaru"}`, 200),
	}
	for _, b := range bodies {
		if strings.Contains(b, "password") || strings.Contains(b, "$2a$") {
			t.Errorf("response membocorkan password: %s", b)
		}
	}

	var stored string
	db.QueryRow(context.Background(), "SELECT password_hash FROM users WHERE id = 1").Scan(&stored)
	if stored == "passwordbaru" || stored == "rahasia123" || !bytes.HasPrefix([]byte(stored), []byte("$2")) {
		t.Errorf("password tidak tersimpan sebagai hash bcrypt: %q", stored)
	}
}
