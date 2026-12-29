package main

// Edge case toko: etalase, akun pembeli, dan pesanan pembeli. Kode seperti O1 merujuk ke rencana
// testing. Butuh TEST_DATABASE_URL seperti api_test.go.

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func escape(s string) string { return url.QueryEscape(s) }

// T1, T4: perubahan status buku langsung terlihat di toko.
func TestStoreFollowsStatus(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/categories", `{"name":"Novel"}`, 201)
	expect(t, h, "POST", "/books", `{"title":"T","author":"A","category_id":1,"status":"draft"}`, 201)
	for _, c := range []struct {
		status string
		books  int
		code   int
	}{{"draft", 0, 404}, {"published", 1, 200}, {"draft", 0, 404}} {
		expect(t, h, "PUT", "/books/1", `{"title":"T","author":"A","status":"`+c.status+`"}`, 200)
		expect(t, h, "GET", "/store/books/1", "", c.code)
		books := decode[List[StoreBook]](t, expect(t, h, "GET", "/store/books", "", 200)).Meta.Total
		cats := decode[List[StoreCategory]](t, expect(t, h, "GET", "/store/categories", "", 200)).Meta.Total
		if books != c.books || cats != c.books {
			t.Errorf("%s: %d buku, %d kategori, want %d", c.status, books, cats, c.books)
		}
	}
}

// T2, T3, O11: ketersediaan mengikuti pesanan, dan stok tetap kembali walau bukunya sudah draft.
func TestAvailabilityFollowsOrders(t *testing.T) {
	admin, api, _, buyer := setupShop(t)
	available := func() bool {
		return decode[StoreBook](t, expect(t, api, "GET", "/store/books/2", "", 200)).Available
	}
	order := `{"items":[{"book_id":2,"quantity":1}]}`
	expectAs(t, api, buyer, "POST", "/store/orders", order, 201)
	if available() {
		t.Error("buku terakhir masih tampil tersedia")
	}
	expectAs(t, api, buyer, "POST", "/store/orders/1/cancel", "", 200)
	if !available() {
		t.Error("buku tidak tersedia lagi setelah pesanannya dibatalkan")
	}
	expectAs(t, api, buyer, "POST", "/store/orders", order, 201)
	expect(t, admin, "PUT", "/books/2", `{"title":"Hujan","author":"Tere Liye","price":98000,"stock":0,"status":"draft"}`, 200)
	expectAs(t, api, buyer, "POST", "/store/orders/2/cancel", "", 200)
	if stock(t, admin, "2") != 1 {
		t.Error("stok buku draft tidak kembali")
	}
}

// T5: urutan tetap stabil walau nilainya sama.
func TestStablePages(t *testing.T) {
	h, db := setup(t)
	_, err := db.Exec(context.Background(), `INSERT INTO books (title, author, price, stock) SELECT 'Sama', 'A', 1000, 1 FROM generate_series(1, 95)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/store/books", "/books"} {
		for _, sort := range []string{"newest", "title", "price_asc", "price_desc"} {
			seen := map[int64]bool{}
			for page := 1; page <= 10; page++ {
				for _, b := range decode[List[struct{ ID int64 }]](t, expect(t, h, "GET", fmt.Sprintf("%s?sort=%s&page=%d", path, sort, page), "", 200)).Data {
					if seen[b.ID] {
						t.Fatalf("%s sort=%s: buku %d tampil dua kali", path, sort, b.ID)
					}
					seen[b.ID] = true
				}
			}
			if len(seen) != 95 {
				t.Errorf("%s sort=%s: %d buku, want 95", path, sort, len(seen))
			}
		}
	}
}

// P1, P2, P3, P7: isian profil tepat di batasnya, dan field yang tidak dikenal.
func TestProfileLimits(t *testing.T) {
	_, db := setup(t)
	api := newAPI(db)
	buyer := register(t, api, nina)
	for _, c := range []struct {
		name, phone, address string
		want                 int
	}{
		{"N", "12345678", "", 200}, {"N", "123456789012345", "", 200}, {"N", "+62 812-3456-7890", "", 200},
		{"N", "1234567", "", 400}, {"N", "1234567890123456", "", 400}, {"N", "812+34567890", "", 400}, {"N", "٠٨١٢٣٤٥٦٧٨٩", "", 400},
		{strings.Repeat("é", 100), "", strings.Repeat("é", 500), 200}, {strings.Repeat("é", 101), "", "", 400}, {"N", "", strings.Repeat("é", 501), 400},
	} {
		code, resp := doAs(t, api, buyer, "PUT", "/store/me", toJSON(map[string]string{"name": c.name, "phone": c.phone, "address": c.address}))
		if code != c.want {
			t.Errorf("%.20s %s %.20s: %d, want %d: %s", c.name, c.phone, c.address, code, c.want, resp)
		}
	}
	a := decode[Account](t, expectAs(t, api, buyer, "PUT", "/store/me", `{"id":99,"email":"x@y.z","has_account":false,"password_hash":"x","name":"Nina"}`, 200))
	if a.ID != 1 || a.Email != "nina@mail.com" {
		t.Errorf("profil = %+v", a)
	}
	buyerLogin(t, api, "nina@mail.com", "rahasia123")
}

// P4, P5, P6: pendaftaran dan penggantian password bersamaan.
func TestAccountRace(t *testing.T) {
	_, db := setup(t)
	api := newAPI(db)
	got := together(8, func(int) int { c, _ := do(t, api, "POST", "/store/auth/register", nina); return c })
	if got[201] != 1 || got[409] != 7 {
		t.Errorf("daftar bersamaan: %v", got)
	}

	token := buyerLogin(t, api, "nina@mail.com", "rahasia123")
	got = together(4, func(i int) int {
		c, _ := doAs(t, api, token, "PUT", "/store/me/password", fmt.Sprintf(`{"current_password":"rahasia123","new_password":"passwordbaru%d"}`, i))
		return c
	})
	api = newAPI(db) // hitungan gagalnya kosong lagi, supaya percobaan di bawah tidak terkunci
	works, current := 0, ""
	for i := range 4 {
		pw := fmt.Sprintf("passwordbaru%d", i)
		if code, _ := do(t, api, "POST", "/store/auth/login", fmt.Sprintf(`{"email":"nina@mail.com","password":%q}`, pw)); code == 200 {
			works, current = works+1, pw
		}
	}
	if got[200] != 1 || got[401]+got[403] != 3 || works != 1 {
		t.Fatalf("ganti password bersamaan: %v, %d password berlaku", got, works)
	}

	token = buyerLogin(t, api, "nina@mail.com", current)
	expectAs(t, api, token, "PUT", "/store/me/password", fmt.Sprintf(`{"current_password":%q,"new_password":%q}`, current, current), 200)
	expectAs(t, api, token, "GET", "/store/me", "", 401)
}

// O1, O5: total dari harga terbesar tidak meluap, dan buku gratis tetap bisa dipesan.
func TestOrderPriceLimits(t *testing.T) {
	admin, api, db, buyer := setupShop(t)
	for i := range 50 { // isi keranjang termahal yang mungkin
		expect(t, admin, "POST", "/books", fmt.Sprintf(`{"title":"Mahal %d","author":"A","price":1000000000,"stock":99}`, i), 201)
	}
	var items []map[string]int
	for i := range 50 {
		items = append(items, map[string]int{"book_id": 4 + i, "quantity": 99})
	}
	o := decode[Order](t, expectAs(t, api, buyer, "POST", "/store/orders", toJSON(map[string]any{"items": items}), 201)) // O3, O4
	if o.Total != 50*99*1_000_000_000 || len(o.Items) != 50 {
		t.Errorf("total = %d, isi = %d", o.Total, len(o.Items))
	}

	expect(t, admin, "POST", "/books", `{"title":"Gratis","author":"A","price":0,"stock":3}`, 201)
	if o := decode[Order](t, expectAs(t, api, buyer, "POST", "/store/orders", `{"items":[{"book_id":54,"quantity":1}],"total":0}`, 201)); o.Total != 0 {
		t.Errorf("total buku gratis = %d", o.Total)
	}

	// Harga sebesar ini hanya bisa masuk lewat psql, atau dari versi lama yang belum membatasinya.
	if _, err := db.Exec(context.Background(), "UPDATE books SET price = 9000000000000000000 WHERE id IN (1, 2)"); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{`{"items":[{"book_id":1,"quantity":3}]}`, `{"items":[{"book_id":1,"quantity":1},{"book_id":2,"quantity":1}]}`, `{"items":[{"book_id":1,"quantity":5}]}`} {
		if code, resp := doAs(t, api, buyer, "POST", "/store/orders", body); code != 409 {
			t.Errorf("%s: %d %s", body, code, resp)
		}
	}
	if stock(t, admin, "1") != 5 {
		t.Error("stok berkurang padahal pesanan ditolak")
	}
}

// O2, O6, O7: isian pesanan yang kosong, null, atau tidak dikenal.
func TestOrderInputEdges(t *testing.T) {
	_, api, _, buyer := setupShop(t)
	o := decode[Order](t, expectAs(t, api, buyer, "POST", "/store/orders",
		`{"items":[{"book_id":1,"quantity":1,"price":1,"title":"X"}],"total":null,"name":"  ","phone":" ","address":"\n","status":"selesai","customer_id":9}`, 201))
	if o.Name != "Nina" || o.Address != "Bandung" || o.Total != 99000 || o.Status != orderUnpaid || o.Items[0].Title != "Bumi" {
		t.Errorf("pesanan = %+v", o)
	}
}

// O8, O9, O10: pesanan bersamaan dengan urutan buku terbalik, dan batas lima pesanan.
func TestOrderRace(t *testing.T) {
	admin, api, _, buyer := setupShop(t)
	oki := register(t, api, `{"name":"Oki","email":"oki@mail.com","password":"rahasia123","phone":"081234567890","address":"Solo"}`)
	expect(t, admin, "PUT", "/books/1", `{"title":"Bumi","author":"Tere Liye","price":1,"stock":500}`, 200)
	expect(t, admin, "PUT", "/books/2", `{"title":"Hujan","author":"Tere Liye","price":1,"stock":500}`, 200)
	got := together(20, func(i int) int {
		token, a, b := buyer, 1, 2
		if i%2 == 0 {
			token, a, b = oki, 2, 1
		}
		c, _ := doAs(t, api, token, "POST", "/store/orders", fmt.Sprintf(`{"items":[{"book_id":%d,"quantity":1},{"book_id":%d,"quantity":1}]}`, a, b))
		return c
	})
	if got[201] != 10 || got[409] != 10 || stock(t, admin, "1") != 490 || stock(t, admin, "2") != 490 {
		t.Errorf("hasil = %v, stok %d dan %d", got, stock(t, admin, "1"), stock(t, admin, "2"))
	}

	one := `{"items":[{"book_id":1,"quantity":1}]}`
	expectAs(t, api, buyer, "POST", "/store/orders", one, 409)
	l := decode[List[Order]](t, expectAs(t, api, buyer, "GET", "/store/orders", "", 200))
	expectAs(t, api, buyer, "POST", fmt.Sprintf("/store/orders/%d/cancel", l.Data[0].ID), "", 200)
	expectAs(t, api, buyer, "POST", "/store/orders", one, 201)
}

// O12, O13: urutan daftar, dan token yang sudah logout.
func TestMyOrders(t *testing.T) {
	admin, api, _, buyer := setupShop(t)
	for range 5 {
		expectAs(t, api, buyer, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":1}]}`, 201)
	}
	var ids []int64
	for page := 1; page <= 4; page++ {
		for _, o := range decode[List[Order]](t, expectAs(t, api, buyer, "GET", fmt.Sprintf("/store/orders?limit=2&page=%d", page), "", 200)).Data {
			ids = append(ids, o.ID)
		}
	}
	if fmt.Sprint(ids) != "[5 4 3 2 1]" {
		t.Errorf("urutan = %v", ids)
	}

	expectAs(t, api, buyer, "POST", "/store/auth/logout", "", 204)
	expectAs(t, api, buyer, "POST", "/store/orders", `{"items":[{"book_id":2,"quantity":1}]}`, 401)
	if stock(t, admin, "2") != 1 {
		t.Error("stok berkurang padahal token sudah logout")
	}
}
