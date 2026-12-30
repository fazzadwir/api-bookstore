package main

// Edge case yang berlaku untuk banyak endpoint sekaligus. Kode seperti U1 merujuk ke rencana testing.
// Butuh TEST_DATABASE_URL seperti api_test.go.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// at mengganti {id} dan {file} di nama route menjadi alamat yang ada di data contoh.
func at(route string) (method, path string) {
	method, path, _ = strings.Cut(route, " ")
	id := "1"
	if strings.HasPrefix(path, "/store/orders") {
		id = "6" // milik siti@mail.com
	}
	return method, strings.NewReplacer("{id}", id, "{file}", "hujan.png").Replace(path)
}

func routes() []string { return slices.Sorted(maps.Keys(loadSpec().ops)) }

// jsonBody mengembalikan contoh body dari openapi.json, atau nil bila endpoint-nya tidak menerima JSON.
func jsonBody(route string) map[string]any {
	var v map[string]any
	json.Unmarshal(loadSpec().ops[route].RequestBody.Content["application/json"].Example, &v)
	return v
}

func toJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// U1, U10, U11: teks apa pun tersimpan utuh, dan karakter NUL tidak pernah menjadi error 500.
func TestTextRoundTrip(t *testing.T) {
	f := newFixture(t)
	fields := map[string][]string{
		"POST /books":               {"title", "author", "publisher", "language", "description"},
		"PUT /books/{id}":           {"title", "author", "publisher", "language", "description"},
		"POST /categories":          {"name"},
		"PUT /categories/{id}":      {"name"},
		"POST /customers":           {"name", "phone", "address"},
		"PUT /customers/{id}":       {"name", "phone", "address"},
		"POST /users":               {"name"},
		"PUT /users/{id}":           {"name"},
		"POST /auth/register":       {"name"},
		"POST /store/auth/register": {"name", "address"},
		"PUT /store/me":             {"name", "address"},
		"POST /store/orders":        {"name", "address"},
	}
	n := 0
	for _, route := range slices.Sorted(maps.Keys(fields)) {
		method, path := at(route)
		for _, field := range fields[route] {
			for _, text := range []string{
				"Emoji 📚👩‍🚀, é ü ñ", "كتاب 本 Книга", `<script>alert("x")</script> & 'kutip'`, `'); DROP TABLE books; --`, "a\x00b", "\x00depan",
			} {
				if field == "phone" && len(text) > maxPhone {
					continue
				}
				n++
				body := jsonBody(route)
				if body == nil {
					t.Fatalf("%s tidak punya contoh body", route)
				}
				text := text
				if strings.HasSuffix(route, "categories") || strings.Contains(route, "categories/") { // nama kategori harus unik
					text += fmt.Sprint(n)
				}
				body[field] = text
				delete(body, "isbn")
				delete(body, "total")
				if _, ok := body["email"]; ok && method == "POST" {
					body["email"] = fmt.Sprintf("u%d@contoh.id", n)
				}
				if route == "POST /store/orders" { // jangan terhalang batas lima pesanan
					body["items"] = []any{map[string]any{"book_id": 1, "quantity": 1}}
					doAs(t, f.api, f.admin, "PUT", fmt.Sprintf("/orders/%d/status", 6+n), `{"status":"diproses"}`)
				}
				code, resp := doAs(t, f.api, f.token(route), method, path, toJSON(body))
				if code == 409 && strings.HasPrefix(resp, `{"error":"masih ada 5`) {
					l := decode[List[Order]](t, expectAs(t, f.api, f.admin, "GET", "/orders?status=menunggu_pembayaran&limit=100", "", 200))
					for _, o := range l.Data {
						expectAs(t, f.api, f.admin, "PUT", fmt.Sprintf("/orders/%d/status", o.ID), `{"status":"dibatalkan"}`, 200)
					}
					code, resp = doAs(t, f.api, f.token(route), method, path, toJSON(body))
				}
				if code/100 != 2 {
					t.Errorf("%s %s = %q: %d %s", route, field, text, code, resp)
					continue
				}
				got := decode[map[string]any](t, resp)
				if c, ok := got["customer"].(map[string]any); ok {
					got = c
				}
				if want := strings.ReplaceAll(text, "\x00", ""); got[field] != want {
					t.Errorf("%s %s = %q, want %q", route, field, got[field], want)
				}
			}
		}
	}
	expectAs(t, f.api, f.admin, "GET", "/books", "", 200) // tabelnya masih ada
}

// U2: halaman yang sangat jauh tidak membuat hitungan offset meluap.
func TestHugePage(t *testing.T) {
	f := newFixture(t)
	lists := 0
	for _, route := range routes() {
		method, path := at(route)
		if method != "GET" || !strings.Contains(string(loadSpec().Paths[path]["get"]), "parameters/Page") && !strings.Contains(string(loadSpec().Paths[path]["get"]), `"page"`) {
			continue
		}
		lists++
		for _, q := range []string{"page=9223372036854775807", "page=922337203685477581&limit=100", "page=99999999999999999999", "page=1000000000&limit=100", "page=4611686018427387905&limit=4"} {
			if code, resp := doAs(t, f.api, f.token(route), "GET", path+"?"+q, ""); code != 200 && code != 400 {
				t.Errorf("GET %s?%s: %d %s", path, q, code, resp)
			}
		}
	}
	if lists != 8 {
		t.Errorf("daftar yang diuji = %d, want 8", lists)
	}
}

// U3, U4: alamat dan metode yang salah.
func TestWrongAddress(t *testing.T) {
	f := newFixture(t)
	for _, c := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/buku", 404}, {"GET", "/books/1/2/3", 404}, {"GET", "/", 404}, {"POST", "/book", 404},
		{"PATCH", "/books", 405}, {"DELETE", "/books", 405}, {"POST", "/books/1", 405}, {"PUT", "/auth/login", 405}, {"GET", "/orders/1/status", 405},
	} {
		if code, resp := doAs(t, f.api, f.admin, c.method, c.path, "{}"); code != c.want {
			t.Errorf("%s %s = %d, want %d: %s", c.method, c.path, code, c.want, resp)
		}
	}
}

// U5, U7, U8: isi request yang bentuknya salah selalu dibalas 400.
func TestMalformedBody(t *testing.T) {
	f := newFixture(t)
	tested := 0
	for _, route := range routes() {
		example := jsonBody(route)
		if example == nil {
			continue
		}
		tested++
		method, path := at(route)
		bad := []string{"", " ", "null", "[]", "5", `"teks"`, "{", toJSON(example) + " abc", toJSON(example) + toJSON(example), toJSON(example)[1:]}
		for field, v := range example {
			body := maps.Clone(example)
			switch v.(type) {
			case string:
				body[field] = 123
			default:
				body[field] = "teks"
			}
			bad = append(bad, toJSON(body))
			body[field] = map[string]any{"a": 1}
			bad = append(bad, toJSON(body))
			if n, ok := v.(float64); ok {
				body[field] = n + 0.5
				bad = append(bad, toJSON(body))
			}
		}
		for _, body := range bad {
			if code, resp := doAs(t, f.api, f.token(route), method, path, body); code != 400 {
				t.Errorf("%s dengan body %.120s: %d %.120s", route, body, code, resp)
			}
		}
	}
	if tested != 16 {
		t.Errorf("endpoint JSON yang diuji = %d, want 16", tested)
	}
}

// U9: id yang tidak muat di 64 bit.
func TestHugeID(t *testing.T) {
	f := newFixture(t)
	for _, route := range routes() {
		method, path, _ := strings.Cut(route, " ")
		if !strings.Contains(path, "{id}") {
			continue
		}
		for _, id := range []string{"9223372036854775808", "99999999999999999999999", "1e3", "%31%20", "+1x"} {
			code, resp := doAs(t, f.api, f.token(route), method, strings.Replace(path, "{id}", id, 1), toJSON(jsonBody(route)))
			if code != 400 {
				t.Errorf("%s dengan id %s: %d %s", route, id, code, resp)
			}
		}
		// Muat di 64 bit, tetapi tidak ada.
		if code, resp := doAs(t, f.api, f.token(route), method, strings.Replace(path, "{id}", "9223372036854775807", 1), toJSON(jsonBody(route))); code != 404 && route != "PUT /books/{id}/cover" {
			t.Errorf("%s dengan id terbesar: %d %s", route, code, resp)
		}
	}
}

// U12, U16: HEAD sama dengan GET tanpa isi, dan tidak ada balasan yang membocorkan password.
func TestHeadAndSecrets(t *testing.T) {
	f := newFixture(t)
	srv := httptest.NewServer(f.api)
	defer srv.Close()
	send := func(method, path, token string) (*http.Response, string) {
		req, _ := http.NewRequest(method, srv.URL+path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res, string(b)
	}
	for _, route := range routes() {
		method, path := at(route)
		if method != "GET" {
			continue
		}
		get, body := send("GET", path, f.token(route))
		head, empty := send("HEAD", path, f.token(route))
		if get.StatusCode != 200 || head.StatusCode != 200 || empty != "" || head.Header.Get("Content-Type") != get.Header.Get("Content-Type") {
			t.Errorf("%s: GET %d, HEAD %d dengan isi %q", route, get.StatusCode, head.StatusCode, empty)
		}
		for _, secret := range []string{"password", "$2a$", "$2b$", "token_version", "hash"} {
			if strings.HasPrefix(get.Header.Get("Content-Type"), "application/json") && strings.Contains(body, secret) {
				t.Errorf("%s membocorkan %q", route, secret)
			}
		}
	}
}

// dbProxy meneruskan koneksi ke database, dan bisa dimatikan untuk meniru database yang mati.
type dbProxy struct {
	addr, target string
	mu           sync.Mutex
	ln           net.Listener
	conns        []net.Conn
}

func (p *dbProxy) start() error {
	ln, err := net.Listen("tcp", p.addr)
	if err != nil {
		return err
	}
	p.mu.Lock()
	p.ln, p.addr = ln, ln.Addr().String()
	p.mu.Unlock()
	go func() {
		for {
			in, err := ln.Accept()
			if err != nil {
				return
			}
			out, err := net.Dial("tcp", p.target)
			if err != nil {
				in.Close()
				continue
			}
			p.mu.Lock()
			p.conns = append(p.conns, in, out)
			p.mu.Unlock()
			go func() { io.Copy(out, in); out.Close() }()
			go func() { io.Copy(in, out); in.Close() }()
		}
	}()
	return nil
}

func (p *dbProxy) stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.ln.Close()
	for _, c := range p.conns {
		c.Close()
	}
	p.conns = nil
}

// U13, U14: saat database mati, detailnya tidak bocor. Setelah hidup lagi, aplikasi pulih sendiri.
func TestDatabaseDown(t *testing.T) {
	f := newFixture(t)
	u, err := url.Parse(os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	proxy := &dbProxy{addr: "127.0.0.1:0", target: u.Host}
	if err := proxy.start(); err != nil {
		t.Fatal(err)
	}
	defer proxy.stop()
	u.Host = proxy.addr
	db, err := pgxpool.New(context.Background(), u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	api := newAPI(db)
	expect(t, api, "GET", "/health", "", 200)
	expectAs(t, api, f.admin, "GET", "/books", "", 200)

	proxy.stop()
	for _, route := range routes() {
		method, path := at(route)
		if route == "GET /covers/{file}" { // gambar contoh ada di dalam program
			expect(t, api, method, path, "", 200)
			continue
		}
		want, msg := 500, "internal server error"
		if route == "GET /health" {
			want, msg = 503, "database unavailable"
		}
		body := expectAs(t, api, f.token(route), method, path, toJSON(jsonBody(route)), want)
		if decode[map[string]string](t, body)["error"] != msg {
			t.Errorf("%s: %s", route, body)
		}
	}

	if err := proxy.start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		code, _ := doAs(t, api, f.admin, "GET", "/books", "")
		if code == 200 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("belum pulih: %d", code)
		}
		time.Sleep(50 * time.Millisecond)
	}
	expect(t, api, "GET", "/health", "", 200)
}

// U15: token tetap berlaku setelah restart, selama JWT_SECRET-nya sama.
func TestTokenSurvivesRestart(t *testing.T) {
	h, db := setup(t)
	expect(t, h, "POST", "/users", budi, 201)
	start := func(secret string) http.Handler {
		t.Setenv("JWT_SECRET", secret)
		api, err := newHandler(db)
		if err != nil {
			t.Fatal(err)
		}
		return api
	}
	secret := strings.Repeat("k", 32)
	token := login(t, start(secret), "budi@toko.id", "rahasia123")
	expectAs(t, start(secret), token, "GET", "/auth/me", "", 200)
	expectAs(t, start(strings.Repeat("x", 32)), token, "GET", "/auth/me", "", 401)
}

// S1: token dari sebelum reset tidak boleh berlaku untuk akun lain yang kebetulan memakai id yang sama,
// walaupun token itu dibuat di detik yang sama dengan reset.
func TestTokenBeforeReset(t *testing.T) {
	f := newFixture(t)
	now := time.Now().Add(2 * time.Second).Unix()
	staff, _ := signToken(testSecret, Claims{UserID: 5, Version: tokenVersion(t, f, "users"), IssuedAt: now, Expires: now + 60})
	buyer, _ := signToken(testSecret, Claims{UserID: 1, Version: tokenVersion(t, f, "customers"), IssuedAt: now, Expires: now + 60, Audience: storeAudience})
	expectAs(t, f.api, staff, "GET", "/auth/me", "", 200)
	expectAs(t, f.api, buyer, "GET", "/store/me", "", 200)
	expectAs(t, f.api, f.admin, "POST", "/reset", "", 200)
	expectAs(t, f.api, staff, "GET", "/auth/me", "", 401)
	expectAs(t, f.api, buyer, "GET", "/store/me", "", 401)
	expectAs(t, f.api, f.admin, "GET", "/auth/me", "", 401)
	expectAs(t, f.api, login(t, f.api, "andi@toko.id", seedPassword), "GET", "/auth/me", "", 200)
}

func tokenVersion(t *testing.T, _ fixture, table string) (v int) {
	t.Helper()
	db, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.QueryRow(context.Background(), "SELECT token_version FROM "+table+" WHERE id = 1").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// S2: reset bersamaan dengan pesanan yang masuk.
func TestResetConcurrent(t *testing.T) {
	f := newFixture(t)
	db, err := pgxpool.New(context.Background(), os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := asAdmin(db)
	var mu sync.Mutex
	codes := map[string]int{}
	var wg sync.WaitGroup
	for i := range 24 {
		wg.Go(func() {
			name, code := "pesanan", 0
			if i%6 == 0 {
				name = "reset"
				code, _ = do(t, h, "POST", "/reset", "")
			} else {
				// Tanpa pengecekan openapi.json: pesanan yang langsung terhapus reset dibalas 404.
				req := httptest.NewRequest("POST", "/store/orders", strings.NewReader(`{"items":[{"book_id":1,"quantity":1},{"book_id":2,"quantity":1}]}`))
				req.Header.Set("Authorization", "Bearer "+f.buyer)
				rec := httptest.NewRecorder()
				f.api.ServeHTTP(rec, req)
				code = rec.Code
			}
			mu.Lock()
			codes[fmt.Sprint(name, " ", code)]++
			mu.Unlock()
		})
	}
	wg.Wait()
	if codes["reset 200"] != 4 || codes["pesanan 500"] != 0 {
		t.Errorf("hasil: %v", codes)
	}
	for path, want := range map[string]int{"/books": 20, "/customers": 12, "/users": 5, "/categories": 6} {
		if l := decode[List[any]](t, expect(t, h, "GET", path, "", 200)); l.Meta.Total != want {
			t.Errorf("%s = %d, want %d", path, l.Meta.Total, want)
		}
	}
	for _, o := range decode[List[Order]](t, expect(t, h, "GET", "/orders?limit=100", "", 200)).Data {
		if len(o.Items) == 0 {
			t.Errorf("pesanan %d kosong", o.ID)
		}
	}
}

// S3: reset yang ditekan beberapa kali sekaligus.
func TestResetTwice(t *testing.T) {
	t.Setenv("ALLOW_RESET", "true")
	h, _ := setup(t)
	if got := together(5, func(int) int { c, _ := do(t, h, "POST", "/reset", ""); return c }); got[200] != 5 {
		t.Errorf("hasil = %v", got)
	}
	if l := decode[List[Book]](t, expect(t, h, "GET", "/books", "", 200)); l.Meta.Total != 20 {
		t.Errorf("buku = %d", l.Meta.Total)
	}
}

// S4, S5: alamat halaman Swagger.
func TestSwaggerAddress(t *testing.T) {
	_, db := setup(t)
	api := newAPI(db)
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, httptest.NewRequest("GET", "/swagger", nil))
	if rec.Code/100 != 3 || rec.Header().Get("Location") != "/swagger/" {
		t.Errorf("/swagger: %d ke %q", rec.Code, rec.Header().Get("Location"))
	}
	expect(t, api, "GET", "/swagger/tidak-ada.js", "", 404)
}
