package main

// Test pesanan. Butuh TEST_DATABASE_URL seperti api_test.go.

import (
	"context"
	"net/http"
	"strconv"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// setupShop membuat dua buku (id 1 stok 5 dan id 2 stok 1), satu draft (id 3), dan satu pembeli.
func setupShop(t *testing.T) (admin, api http.Handler, db *pgxpool.Pool, buyer string) {
	admin, db = setup(t)
	api = newAPI(db)
	expect(t, admin, "POST", "/books", `{"title":"Bumi","author":"Tere Liye","price":99000,"stock":5}`, 201)
	expect(t, admin, "POST", "/books", `{"title":"Hujan","author":"Tere Liye","price":98000,"stock":1}`, 201)
	expect(t, admin, "POST", "/books", `{"title":"Rahasia","author":"X","price":1,"stock":9,"status":"draft"}`, 201)
	return admin, api, db, register(t, api, nina)
}

func register(t *testing.T, api http.Handler, body string) string {
	return decode[AccountResult](t, expect(t, api, "POST", "/store/auth/register", body, 201)).Token
}

func stock(t *testing.T, admin http.Handler, id string) int {
	return decode[Book](t, expect(t, admin, "GET", "/books/"+id, "", 200)).Stock
}

func TestOrderFlow(t *testing.T) {
	admin, api, _, buyer := setupShop(t)

	// Alamat diambil dari profil. Harga dan judul dari database.
	o := decode[Order](t, expectAs(t, api, buyer, "POST", "/store/orders",
		`{"items":[{"book_id":2,"quantity":1},{"book_id":1,"quantity":2}],"total":296000}`, 201))
	if o.Status != orderUnpaid || o.Total != 296000 || o.Address != "Bandung" || o.Customer != nil ||
		len(o.Items) != 2 || o.Items[0].Title != "Bumi" || o.Items[0].Quantity != 2 {
		t.Errorf("pesanan = %+v", o)
	}
	if stock(t, admin, "1") != 3 || stock(t, admin, "2") != 0 {
		t.Error("stok tidak berkurang")
	}

	// Perubahan harga dan profil tidak mengubah pesanan lama.
	expect(t, admin, "PUT", "/books/1", `{"title":"Bumi 2","author":"Tere Liye","price":1,"stock":3}`, 200)
	expectAs(t, api, buyer, "PUT", "/store/me", `{"name":"Nina","phone":"081234567890","address":"Jakarta"}`, 200)
	o = decode[Order](t, expectAs(t, api, buyer, "GET", "/store/orders/1", "", 200))
	if o.Total != 296000 || o.Items[0].Title != "Bumi" || o.Items[0].Price != 99000 || o.Address != "Bandung" {
		t.Errorf("pesanan ikut berubah: %+v", o)
	}

	// Admin memproses sampai selesai. Lompat atau mundur ditolak.
	for _, s := range []string{orderShipped, orderDone, orderUnpaid} {
		expect(t, admin, "PUT", "/orders/1/status", `{"status":"`+s+`"}`, 409)
	}
	expect(t, admin, "PUT", "/orders/1/status", `{"status":"lunas"}`, 400)
	expect(t, admin, "PUT", "/orders/99/status", `{"status":"diproses"}`, 404)
	for _, s := range []string{orderPaid, orderShipped, orderDone} {
		o = decode[Order](t, expect(t, admin, "PUT", "/orders/1/status", `{"status":"`+s+`"}`, 200))
		if o.Status != s || o.Customer == nil || o.Customer.Email != "nina@mail.com" {
			t.Errorf("setelah %s: %+v", s, o)
		}
		expectAs(t, api, buyer, "POST", "/store/orders/1/cancel", "", 409)
	}
	expect(t, admin, "PUT", "/orders/1/status", `{"status":"dibatalkan"}`, 409)

	// Buku dan customer yang punya pesanan tidak bisa dihapus.
	expect(t, admin, "DELETE", "/books/1", "", 409)
	expect(t, admin, "DELETE", "/books/3", "", 204)
	expect(t, admin, "DELETE", "/customers/1", "", 409)
}

func TestOrderCancel(t *testing.T) {
	admin, api, _, buyer := setupShop(t)
	order := `{"items":[{"book_id":1,"quantity":2},{"book_id":2,"quantity":1}]}`

	expectAs(t, api, buyer, "POST", "/store/orders", order, 201)
	o := decode[Order](t, expectAs(t, api, buyer, "POST", "/store/orders/1/cancel", "", 200))
	expectAs(t, api, buyer, "POST", "/store/orders/1/cancel", "", 409) // stok tidak kembali dua kali
	if o.Status != orderCancelled || stock(t, admin, "1") != 5 || stock(t, admin, "2") != 1 {
		t.Error("stok tidak kembali")
	}

	// Admin bisa membatalkan pesanan yang sudah dibayar.
	expectAs(t, api, buyer, "POST", "/store/orders", order, 201)
	expect(t, admin, "PUT", "/orders/2/status", `{"status":"diproses"}`, 200)
	expect(t, admin, "PUT", "/orders/2/status", `{"status":"dibatalkan"}`, 200)
	if stock(t, admin, "1") != 5 {
		t.Error("stok tidak kembali setelah dibatalkan admin")
	}
}

func TestOrderRejected(t *testing.T) {
	admin, api, _, buyer := setupShop(t)
	for _, bad := range []string{
		`{}`, `{"items":[]}`, `{rusak`,
		`{"items":[{"book_id":0,"quantity":1}]}`, `{"items":[{"book_id":1,"quantity":0}]}`,
		`{"items":[{"book_id":1,"quantity":-1}]}`, `{"items":[{"book_id":1,"quantity":100}]}`,
		`{"items":[{"book_id":1,"quantity":1},{"book_id":1,"quantity":1}]}`,
		`{"items":[{"book_id":1,"quantity":1}],"phone":"abc"}`,
	} {
		expectAs(t, api, buyer, "POST", "/store/orders", bad, 400)
	}

	// Satu buku gagal, semuanya batal: stok buku 1 tidak boleh berkurang.
	for _, conflict := range []string{
		`{"items":[{"book_id":1,"quantity":1},{"book_id":2,"quantity":2}]}`, // stok kurang
		`{"items":[{"book_id":1,"quantity":1},{"book_id":3,"quantity":1}]}`, // draft
		`{"items":[{"book_id":1,"quantity":1},{"book_id":9,"quantity":1}]}`, // tidak ada
		`{"items":[{"book_id":1,"quantity":1}],"total":1}`,                  // harga berubah
	} {
		expectAs(t, api, buyer, "POST", "/store/orders", conflict, 409)
	}
	if stock(t, admin, "1") != 5 {
		t.Error("stok berkurang padahal pesanan ditolak")
	}

	// Tanpa alamat di profil maupun di pesanan.
	oki := register(t, api, `{"name":"Oki","email":"oki@mail.com","password":"rahasia123"}`)
	expectAs(t, api, oki, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":1}]}`, 400)
	expectAs(t, api, oki, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":1}],"phone":"081234567890"}`, 400)
	o := decode[Order](t, expectAs(t, api, oki, "POST", "/store/orders",
		`{"items":[{"book_id":1,"quantity":1}],"name":"Ibu Oki","phone":"081234567890","address":"Solo"}`, 201))
	if o.Name != "Ibu Oki" || o.Address != "Solo" {
		t.Errorf("tujuan = %+v", o)
	}

	// Pesanan orang lain tidak terlihat dan tidak bisa dibatalkan.
	expectAs(t, api, buyer, "GET", "/store/orders/1", "", 404)
	expectAs(t, api, buyer, "POST", "/store/orders/1/cancel", "", 404)
	if l := decode[List[Order]](t, expectAs(t, api, buyer, "GET", "/store/orders", "", 200)); len(l.Data) != 0 {
		t.Errorf("pesanan orang lain terlihat: %+v", l.Data)
	}

	// Paling banyak lima pesanan yang belum dibayar.
	expect(t, admin, "PUT", "/books/1", `{"title":"Bumi","author":"Tere Liye","price":99000,"stock":50}`, 200)
	for range maxUnpaidOrders - 1 {
		expectAs(t, api, oki, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":1}],"phone":"081234567890","address":"Solo"}`, 201)
	}
	expectAs(t, api, oki, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":1}],"phone":"081234567890","address":"Solo"}`, 409)
}

func TestOrderAdminList(t *testing.T) {
	admin, api, _, buyer := setupShop(t)
	for range 3 {
		expectAs(t, api, buyer, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":1}]}`, 201)
	}
	expect(t, admin, "PUT", "/orders/2/status", `{"status":"diproses"}`, 200)
	for query, want := range map[string]int{"": 3, "status=diproses": 1, "q=NINA": 3, "q=mail.com": 3, "q=tidak": 0, "status=selesai": 0} {
		l := decode[List[Order]](t, expect(t, admin, "GET", "/orders?limit=2&"+query, "", 200))
		if l.Meta.Total != want {
			t.Errorf("%q: total = %d, want %d", query, l.Meta.Total, want)
		}
		for _, o := range l.Data {
			if len(o.Items) != 1 {
				t.Errorf("%q: isi pesanan %d = %+v", query, o.ID, o.Items)
			}
		}
	}
	expect(t, admin, "GET", "/orders?status=x", "", 400)
	expect(t, admin, "GET", "/orders/x", "", 400)
	expect(t, admin, "GET", "/orders/99", "", 404)
}

// Dua puluh pesanan bersamaan untuk lima buku: tepat lima yang berhasil, dan stok tidak minus.
func TestOrderConcurrent(t *testing.T) {
	admin, api, db, _ := setupShop(t)
	tokens := make([]string, 20)
	for i := range tokens {
		n := strconv.Itoa(i)
		tokens[i] = register(t, api, `{"name":"P","email":"p`+n+`@mail.com","password":"rahasia123","phone":"081234567890","address":"Solo"}`)
	}

	codes := make([]int, len(tokens))
	var wg sync.WaitGroup
	for i, token := range tokens {
		wg.Go(func() {
			codes[i], _ = doAs(t, api, token, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":1}]}`)
		})
	}
	wg.Wait()
	count := map[int]int{}
	for _, c := range codes {
		count[c]++
	}
	if count[201] != 5 || count[409] != 15 || stock(t, admin, "1") != 0 {
		t.Errorf("hasil = %v, stok = %d", count, stock(t, admin, "1"))
	}

	// Sepuluh pembatalan bersamaan untuk satu pesanan: stok kembali satu kali saja.
	var id int64
	var email string
	err := db.QueryRow(context.Background(),
		"SELECT o.id, c.email FROM orders o JOIN customers c ON c.id = o.customer_id LIMIT 1").Scan(&id, &email)
	if err != nil {
		t.Fatal(err)
	}
	token := decode[AccountResult](t, expect(t, api, "POST", "/store/auth/login", `{"email":"`+email+`","password":"rahasia123"}`, 200)).Token
	for range 10 {
		wg.Go(func() { doAs(t, api, token, "POST", "/store/orders/"+strconv.FormatInt(id, 10)+"/cancel", "") })
	}
	wg.Wait()
	if got := stock(t, admin, "1"); got != 1 {
		t.Errorf("stok setelah dibatalkan = %d, want 1", got)
	}
}
