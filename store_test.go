package main

// Test etalase pembeli. Butuh TEST_DATABASE_URL seperti api_test.go.

import (
	"strings"
	"testing"
)

func storeTitles(l List[StoreBook]) string {
	var s []string
	for _, b := range l.Data {
		s = append(s, b.Title)
	}
	return strings.Join(s, ",")
}

func TestStore(t *testing.T) {
	h, _ := setup(t)
	for _, name := range []string{"Novel", "Komik", "Kosong"} {
		expect(t, h, "POST", "/categories", `{"name":"`+name+`"}`, 201)
	}
	for _, b := range []string{
		`"title":"Bumi","author":"Tere Liye","price":300,"stock":7,"category_id":1`,
		`"title":"Laskar Pelangi","author":"Andrea Hirata","price":100,"stock":0,"category_id":1`,
		`"title":"Tanpa Kategori","author":"X","price":200,"stock":1`,
		`"title":"Rahasia","author":"Andrea Hirata","price":50,"stock":1,"category_id":2,"status":"draft"`,
	} {
		expect(t, h, "POST", "/books", "{"+b+"}", 201)
	}

	for query, want := range map[string]string{
		"":                              "Tanpa Kategori,Laskar Pelangi,Bumi", // terbaru dulu, tanpa draft
		"?status=draft":                 "Tanpa Kategori,Laskar Pelangi,Bumi", // status dari URL diabaikan
		"?q=andrea":                     "Laskar Pelangi",
		"?q=rahasia":                    "",
		"?category=novel":               "Laskar Pelangi,Bumi",
		"?category=komik":               "", // isinya hanya draft
		"?category=tidak-ada":           "",
		"?in_stock=true":                "Tanpa Kategori,Bumi",
		"?in_stock=false":               "Tanpa Kategori,Laskar Pelangi,Bumi",
		"?q=%00andrea%FF":               "Laskar Pelangi", // karakter rusak dibuang
		"?category=novel%00":            "Laskar Pelangi,Bumi",
		"?sort=price_asc":               "Laskar Pelangi,Tanpa Kategori,Bumi",
		"?category=novel&in_stock=true": "Bumi",
	} {
		l := decode[List[StoreBook]](t, expect(t, h, "GET", "/store/books"+query, "", 200))
		if storeTitles(l) != want || l.Meta.Total != len(l.Data) {
			t.Errorf("GET /store/books%s = %q (total %d), want %q", query, storeTitles(l), l.Meta.Total, want)
		}
	}
	for _, query := range []string{"sort=id", "sort=x", "in_stock=1", "page=0", "limit=x"} {
		expect(t, h, "GET", "/store/books?"+query, "", 400)
	}

	// Pembeli tahu tersedia atau habis, bukan jumlah stok dan status.
	if b := decode[StoreBook](t, expect(t, h, "GET", "/store/books/1", "", 200)); !b.Available || b.Category.Slug != "novel" {
		t.Errorf("buku 1 = %+v", b)
	}
	if b := decode[StoreBook](t, expect(t, h, "GET", "/store/books/2", "", 200)); b.Available {
		t.Errorf("buku habis tampil tersedia: %+v", b)
	}
	for _, path := range []string{"/store/books", "/store/books/1"} {
		body := expect(t, h, "GET", path, "", 200)
		for _, field := range []string{`"stock"`, `"status"`, `"created_at"`, `"updated_at"`} {
			if strings.Contains(body, field) {
				t.Errorf("GET %s membocorkan %s: %s", path, field, body)
			}
		}
	}

	// Draft dan buku yang tidak ada dibalas sama persis.
	draft := expect(t, h, "GET", "/store/books/4", "", 404)
	if missing := expect(t, h, "GET", "/store/books/999", "", 404); draft != missing {
		t.Errorf("draft = %s, tidak ada = %s", draft, missing)
	}
	expect(t, h, "GET", "/store/books/x", "", 400)

	// Kategori: hanya yang punya buku tampil.
	c := decode[List[StoreCategory]](t, expect(t, h, "GET", "/store/categories", "", 200))
	if len(c.Data) != 1 || c.Meta.Total != 1 || c.Data[0].Slug != "novel" || c.Data[0].BookCount != 2 {
		t.Errorf("kategori = %+v", c)
	}
	expect(t, h, "GET", "/store/categories?page=0", "", 400)

	// Etalase tidak bisa dipakai untuk mengubah data.
	for _, method := range []string{"POST", "PUT", "DELETE"} {
		if code, _ := do(t, h, method, "/store/books/1", "{}"); code != 405 {
			t.Errorf("%s /store/books/1 = %d, want 405", method, code)
		}
	}
}
