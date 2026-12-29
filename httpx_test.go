package main

// Unit test helper. Tidak butuh database: jalan dengan `go test ./...` kapan saja.

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// Halaman docs tidak butuh database, jadi newMux(nil, nil) cukup.
func TestDocs(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux(nil, nil).ServeHTTP(rec, httptest.NewRequest("GET", "/docs", nil))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("GET /docs: status %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
	}

	// Setiap endpoint harus ada di halaman docs. Tambah endpoint baru? Tambahkan juga di docs/index.html.
	html := rec.Body.String()
	for _, ep := range []string{
		`method: "GET", path: "/health"`,
		`method: "GET", path: "/books?`, `method: "GET", path: "/books/1"`, `method: "POST", path: "/books"`,
		`method: "PUT", path: "/books/1"`, `method: "DELETE", path: "/books/1"`,
		`method: "PUT", path: "/books/1/cover"`, `method: "DELETE", path: "/books/2/cover"`, `method: "GET", path: "/covers/`,
		`method: "GET", path: "/categories?`, `method: "GET", path: "/categories/1"`, `method: "POST", path: "/categories"`,
		`method: "PUT", path: "/categories/1"`, `method: "DELETE", path: "/categories/1"`,
		`method: "GET", path: "/customers?`, `method: "GET", path: "/customers/1"`, `method: "POST", path: "/customers"`,
		`method: "PUT", path: "/customers/1"`, `method: "DELETE", path: "/customers/1"`,
		`method: "GET", path: "/users?`, `method: "GET", path: "/users/1"`, `method: "POST", path: "/users"`,
		`method: "PUT", path: "/users/1"`, `method: "DELETE", path: "/users/1"`,
		`method: "POST", path: "/users/6/approve"`, `method: "POST", path: "/auth/register"`,
		`method: "POST", path: "/auth/login"`, `method: "GET", path: "/auth/me"`, `method: "POST", path: "/auth/logout"`,
	} {
		if !strings.Contains(html, ep) {
			t.Errorf("endpoint %s belum ada di docs/index.html", ep)
		}
	}
}

func TestParseID(t *testing.T) {
	tests := []struct {
		raw     string
		want    int64
		wantErr bool
	}{
		{"1", 1, false},
		{"42", 42, false},
		{"abc", 0, true},
		{"0", 0, true},
		{"-1", 0, true},
		{"1.5", 0, true},
	}
	for _, tt := range tests {
		r := httptest.NewRequest("GET", "/books/"+tt.raw, nil)
		r.SetPathValue("id", tt.raw)
		got, err := parseID(r)
		if (err != nil) != tt.wantErr || got != tt.want {
			t.Errorf("parseID(%q) = %d, err=%v; want %d, wantErr=%v", tt.raw, got, err, tt.want, tt.wantErr)
		}
	}
}

func TestParsePage(t *testing.T) {
	tests := []struct {
		query     string
		wantPage  int
		wantLimit int
		wantErr   bool
	}{
		{"", 1, 10, false},
		{"?page=2&limit=5", 2, 5, false},
		{"?limit=1000", 1, 100, false}, // dibatasi maksimum 100
		{"?page=abc", 0, 0, true},
		{"?page=0", 0, 0, true},
		{"?page=-1", 0, 0, true},
		{"?limit=0", 0, 0, true},
	}
	for _, tt := range tests {
		r := httptest.NewRequest("GET", "/books"+tt.query, nil)
		p, err := parsePage(r)
		if (err != nil) != tt.wantErr {
			t.Errorf("parsePage(%q) err=%v, wantErr=%v", tt.query, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && (p.Page != tt.wantPage || p.Limit != tt.wantLimit) {
			t.Errorf("parsePage(%q) = page %d limit %d; want page %d limit %d",
				tt.query, p.Page, p.Limit, tt.wantPage, tt.wantLimit)
		}
	}
}

func TestPageOffset(t *testing.T) {
	if got := (Page{Page: 3, Limit: 10}).Offset(); got != 20 {
		t.Errorf("Offset() = %d, want 20", got)
	}
}

func TestValidEmail(t *testing.T) {
	for s, want := range map[string]bool{
		"budi@toko.id": true,
		"siti":         false,
		"@toko.id":     false,
		"budi@":        false,
		"":             false,
	} {
		if got := validEmail(s); got != want {
			t.Errorf("validEmail(%q) = %v, want %v", s, got, want)
		}
	}
}
