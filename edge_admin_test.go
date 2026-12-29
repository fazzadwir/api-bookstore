package main

// Edge case back office: akun staf, buku, cover, kategori, customer, dan status pesanan.
// Kode seperti A1 merujuk ke rencana testing. Butuh TEST_DATABASE_URL seperti api_test.go.

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// together menjalankan n request sekaligus, lalu menghitung statusnya.
func together(n int, send func(i int) int) map[int]int {
	codes := make([]int, n)
	ready := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { <-ready; codes[i] = send(i) })
	}
	close(ready)
	wg.Wait()
	count := map[int]int{}
	for _, c := range codes {
		count[c]++
	}
	return count
}

// randomText menghasilkan huruf acak, supaya Postgres tidak bisa memampatkannya.
func randomText(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)[:n]
}

// ---------- akun staf ----------

// A3: email raksasa tidak muat di index database.
func TestLongEmail(t *testing.T) {
	h, _ := setup(t)
	email := randomText(5000) + "@toko.id"
	expect(t, h, "POST", "/users", budi, 201)
	user := fmt.Sprintf(`{"name":"A","email":%q,"password":"rahasia123","role":"staff"}`, email)
	expect(t, h, "POST", "/users", user, 400)
	expect(t, h, "PUT", "/users/1", user, 400)
	expect(t, h, "POST", "/auth/register", user, 400)
	expect(t, h, "POST", "/customers", user, 400)
	expect(t, h, "POST", "/auth/login", user, 401)

	local := strings.Repeat("a", 254-len("@toko.id")) // tepat 254 karakter
	expect(t, h, "POST", "/auth/register", fmt.Sprintf(`{"name":"A","email":"%s@toko.id","password":"rahasia123"}`, local), 201)
	expect(t, h, "POST", "/auth/register", fmt.Sprintf(`{"name":"A","email":"%sa@toko.id","password":"rahasia123"}`, local), 400)
}

// A4, A5: batas panjang password.
func TestPasswordLimits(t *testing.T) {
	h, _ := setup(t)
	for i, pw := range []string{"12345678", strings.Repeat("x", 72), strings.Repeat("é", 36)} {
		email := fmt.Sprintf("u%d@toko.id", i)
		expect(t, h, "POST", "/users", fmt.Sprintf(`{"name":"A","email":%q,"password":%q,"role":"staff"}`, email, pw), 201)
		login(t, h, email, pw)
	}
	for _, pw := range []string{"1234567", strings.Repeat("x", 73), strings.Repeat("é", 40)} {
		expect(t, h, "POST", "/auth/register", fmt.Sprintf(`{"name":"A","email":"z@toko.id","password":%q}`, pw), 400)
	}
}

// A6: dua pendaftaran bersamaan dengan email yang sama.
func TestRegisterSameTime(t *testing.T) {
	h, _ := setup(t)
	got := together(8, func(int) int { c, _ := do(t, h, "POST", "/auth/register", fitri); return c })
	if got[201] != 1 || got[409] != 7 {
		t.Errorf("hasil = %v", got)
	}
}

// A7, A8, A11, A12, A13: perubahan status akun langsung terasa.
func TestStaffLifecycle(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/users", andi, 201)
	expect(t, h, "POST", "/users", strings.Replace(budi, "staff", "admin", 1), 201)
	id := decode[User](t, expect(t, h, "POST", "/auth/register", fitri, 201)).ID
	path := fmt.Sprintf("/users/%d", id)

	edited := decode[User](t, expect(t, h, "PUT", path, `{"name":"Fitri A","email":"fitri@toko.id","role":"staff"}`, 200))
	if edited.Status != "pending" {
		t.Errorf("mengedit pendaftar mengaktifkannya: %+v", edited)
	}
	if l := decode[List[User]](t, expect(t, h, "GET", "/users?status=active", "", 200)); l.Meta.Total != 2 {
		t.Errorf("user aktif = %d, want 2", l.Meta.Total)
	}
	expect(t, h, "DELETE", path, "", 204) // ditolak
	expect(t, h, "POST", "/auth/login", `{"email":"fitri@toko.id","password":"rahasia123"}`, 401)

	if u := decode[User](t, expect(t, h, "POST", "/users/1/approve", "", 200)); u.Status != "active" || u.Role != "admin" {
		t.Errorf("menyetujui akun aktif mengubahnya: %+v", u)
	}

	first, second := login(t, h, "andi@toko.id", "rahasia123"), login(t, h, "budi@toko.id", "rahasia123")
	expectAs(t, h, first, "DELETE", "/users/2", "", 204)
	expectAs(t, h, second, "GET", "/auth/me", "", 401)
}

// A9: kunci login terbuka sendiri setelah 15 menit.
func TestLoginLockExpires(t *testing.T) {
	fails := func(ago time.Duration) *loginLimiter {
		at := time.Now().Add(-ago)
		return &loginLimiter{fails: map[string][]time.Time{"a": {at, at, at, at, at}}}
	}
	if !fails(14 * time.Minute).locked("a") {
		t.Error("terbuka sebelum 15 menit")
	}
	if fails(15*time.Minute + time.Second).locked("a") {
		t.Error("masih terkunci setelah 15 menit")
	}
}

// A10: kunci login staf dan pembeli terpisah.
func TestLockIsSeparate(t *testing.T) {
	h, db := setup(t)
	api := newAPI(db)
	expect(t, h, "POST", "/users", budi, 201)
	register(t, api, `{"name":"Budi","email":"budi@toko.id","password":"rahasia123"}`)
	for range maxLoginFails {
		expect(t, api, "POST", "/auth/login", `{"email":"budi@toko.id","password":"salah"}`, 401)
	}
	expect(t, api, "POST", "/auth/login", `{"email":"budi@toko.id","password":"rahasia123"}`, 429)
	buyerLogin(t, api, "budi@toko.id", "rahasia123")
}

// ---------- buku ----------

// B1, B4, B5, B6, B9: angka di tepi batasnya.
func TestBookNumberLimits(t *testing.T) {
	h, _ := setup(t)
	year := time.Now().Year()
	for extra, want := range map[string]int{
		`"stock":2147483648`: 400, `"stock":9223372036854775807`: 400, `"stock":99999999999999999999`: 400,
		`"price":9223372036854775807`: 400, `"price":1000.5`: 400,
		`"stock":1000000000,"price":1000000000`: 201, `"stock":1000000001`: 400, `"price":1000000001`: 400,
		`"published_year":1000`: 201, fmt.Sprintf(`"published_year":%d`, year+1): 201, fmt.Sprintf(`"published_year":%d`, year+2): 400,
		`"pages":1`: 201, `"pages":100000`: 201, `"pages":100001`: 400,
		`"category_id":99999999999999999999`: 400, `"category_id":9223372036854775807`: 400,
	} {
		body := `{"title":"T","author":"A",` + extra + `}`
		if code, resp := do(t, h, "POST", "/books", body); code != want {
			t.Errorf("%s: %d, want %d: %s", extra, code, want, resp)
		}
	}
	expect(t, h, "GET", "/books?category_id=99999999999999999999", "", 400)
	expect(t, h, "GET", "/books?category_id=9223372036854775807", "", 200)
}

// B7, B8, B12: ISBN yang sama.
func TestISBNAgain(t *testing.T) {
	h, _ := setup(t)
	const book = `{"title":"T","author":"A","isbn":"%s"}`
	got := together(8, func(int) int {
		c, _ := do(t, h, "POST", "/books", fmt.Sprintf(book, "9780306406157"))
		return c
	})
	if got[201] != 1 || got[409] != 7 {
		t.Errorf("hasil = %v", got)
	}
	expect(t, h, "POST", "/books", fmt.Sprintf(book, "978-0-306-40615-7"), 409)
	id := decode[List[Book]](t, expect(t, h, "GET", "/books", "", 200)).Data[0].ID
	expect(t, h, "PUT", fmt.Sprintf("/books/%d", id), fmt.Sprintf(book, "978-0-306-40615-7"), 200)
}

// B10: kata kunci yang sangat panjang.
func TestLongSearch(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/books", buku, 201)
	for _, path := range []string{"/books", "/store/books", "/orders"} {
		if body := expect(t, h, "GET", path+"?q="+strings.Repeat("a%25_", 1000), "", 200); !strings.Contains(body, `"data":[]`) {
			t.Errorf("%s: %.100s", path, body)
		}
	}
}

// B11: dua edit bersamaan tidak tercampur.
func TestBookEditedTogether(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/books", buku, 201)
	for range 5 {
		got := together(6, func(i int) int {
			c, _ := do(t, h, "PUT", "/books/1", fmt.Sprintf(`{"title":"T%d","author":"A%d","price":%d,"stock":%d,"publisher":"P%d"}`, i, i, i, i, i))
			return c
		})
		b := decode[Book](t, expect(t, h, "GET", "/books/1", "", 200))
		n := strconv.Itoa(b.Stock)
		if got[200] != 6 || b.Title != "T"+n || b.Author != "A"+n || b.Publisher != "P"+n || b.Price != int64(b.Stock) {
			t.Errorf("hasil = %v, buku = %+v", got, b)
		}
	}
}

// B2: menunggu keputusan aturan. PUT /books mengirim stok yang dilihat admin saat membuka form.
func TestStockNotOverwritten(t *testing.T) {
	t.Skip("aturannya belum diputuskan")
	admin, api, _, buyer := setupShop(t)
	seen := stock(t, admin, "1")
	expectAs(t, api, buyer, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":2}]}`, 201)
	expect(t, admin, "PUT", "/books/1", fmt.Sprintf(`{"title":"Judul baru","author":"Tere Liye","price":99000,"stock":%d}`, seen), 200)
	if got := stock(t, admin, "1"); got != seen-2 {
		t.Errorf("stok = %d, want %d", got, seen-2)
	}
}

// ---------- cover ----------

func noise(t *testing.T, format string) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 300, 400))
	rand.Read(img.Pix)
	var buf strings.Builder
	var err error
	if format == "png" {
		err = png.Encode(&buf, img)
	} else {
		err = jpeg.Encode(&buf, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

// B3: gambar yang terpotong di tengah tidak menjadi cover.
func TestBrokenCover(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/books", buku, 201)
	for _, format := range []string{"png", "jpeg"} {
		img := noise(t, format)
		expect(t, h, "PUT", "/books/1/cover", img, 200)
		expect(t, h, "PUT", "/books/1/cover", img+"ekor tambahan dari kamera", 200)
		if code, _ := do(t, h, "PUT", "/books/1/cover", img[:len(img)/2]); code != 415 {
			t.Errorf("%s terpotong: %d, want 415", format, code)
		}
	}
	if len(uploads(t)) != 1 {
		t.Errorf("file = %v", uploads(t))
	}
}

// B13, B14, B15: ukuran tepat di batas, dan upload bersamaan.
func TestCoverLimits(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/books", buku, 201)
	small := picture(t, "png", 4, 4)
	expect(t, h, "PUT", "/books/1/cover", small+strings.Repeat("\x00", maxCoverBytes-len(small)), 200)
	expect(t, h, "PUT", "/books/1/cover", small+strings.Repeat("\x00", maxCoverBytes-len(small)+1), 413)
	expect(t, h, "PUT", "/books/1/cover", picture(t, "png", maxCoverSide, maxCoverSide), 200)

	for range 5 {
		got := together(6, func(int) int { c, _ := do(t, h, "PUT", "/books/1/cover", small); return c })
		b := decode[Book](t, expect(t, h, "GET", "/books/1", "", 200))
		if got[200] != 6 || len(uploads(t)) != 1 {
			t.Fatalf("hasil = %v, file = %v", got, uploads(t))
		}
		expect(t, h, "GET", *b.CoverURL, "", 200)
	}
}

// ---------- kategori ----------

// K1, K2, K3, K5: nama di tepi batas, huruf non-Latin, dan perubahan nama.
func TestCategoryNames(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/categories", `{"name":"`+strings.Repeat("a", 60)+`"}`, 201)
	for i, name := range []string{"كتب الأطفال", "日本の小説"} {
		c := decode[Category](t, expect(t, h, "POST", "/categories", fmt.Sprintf(`{"name":%q}`, name), 201))
		expect(t, h, "POST", "/books", fmt.Sprintf(`{"title":"B%d","author":"A","category_id":%d}`, i, c.ID), 201)
		l := decode[List[StoreBook]](t, expect(t, h, "GET", "/store/books?category="+escape(c.Slug), "", 200))
		if l.Meta.Total != 1 {
			t.Errorf("filter %q = %d buku", c.Slug, l.Meta.Total)
		}
		path := fmt.Sprintf("/categories/%d", c.ID)
		expect(t, h, "PUT", path, fmt.Sprintf(`{"name":%q}`, name), 200) // nama yang sama
		expect(t, h, "PUT", path, fmt.Sprintf(`{"name":"Baru %d"}`, i), 200)
		for slug, want := range map[string]int{c.Slug: 0, fmt.Sprintf("baru-%d", i): 1} {
			if l := decode[List[StoreBook]](t, expect(t, h, "GET", "/store/books?category="+escape(slug), "", 200)); l.Meta.Total != want {
				t.Errorf("setelah ganti nama, filter %q = %d buku, want %d", slug, l.Meta.Total, want)
			}
		}
	}
}

// K4: kategori dihapus saat bukunya sedang ditambahkan.
func TestCategoryDeletedWhileUsed(t *testing.T) {
	h, _ := setup(t)
	for i := range 20 {
		c := decode[Category](t, expect(t, h, "POST", "/categories", fmt.Sprintf(`{"name":"K%d"}`, i), 201))
		got := together(2, func(n int) int {
			if n == 0 {
				code, _ := do(t, h, "DELETE", fmt.Sprintf("/categories/%d", c.ID), "")
				return code
			}
			code, _ := do(t, h, "POST", "/books", fmt.Sprintf(`{"title":"B","author":"A","category_id":%d}`, c.ID))
			return code
		})
		if !(got[204] == 1 && got[400] == 1) && !(got[409] == 1 && got[201] == 1) {
			t.Errorf("hasil = %v", got)
		}
	}
	for _, b := range decode[List[Book]](t, expect(t, h, "GET", "/books?limit=100", "", 200)).Data {
		if b.Category == nil {
			t.Errorf("buku %d kehilangan kategori", b.ID)
		}
	}
}

// ---------- customer ----------

func TestCustomerAccountEdges(t *testing.T) {
	admin, api, _, buyer := setupShop(t)

	// C1: telepon aneh dari staf baru ditolak saat pembeli memesan, dengan pesan yang jelas.
	expect(t, admin, "PUT", "/customers/1", `{"name":"Nina","email":"nina@mail.com","phone":"tanya kakaknya","address":"Bandung"}`, 200)
	if body := expectAs(t, api, buyer, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":1}]}`, 400); !strings.Contains(body, "phone") {
		t.Errorf("pesan tidak menyebut telepon: %s", body)
	}

	// C2: customer tanpa akun boleh memakai email yang sama.
	expect(t, admin, "POST", "/customers", `{"name":"Nina kedua","email":"NINA@mail.com"}`, 201)
	if a := decode[Account](t, expectAs(t, api, buyerLogin(t, api, "nina@mail.com", "rahasia123"), "GET", "/store/me", "", 200)); a.ID != 1 {
		t.Errorf("login masuk ke customer %d", a.ID)
	}
	expect(t, admin, "DELETE", "/customers/2", "", 204)

	// C3: akun dihapus, lalu mendaftar lagi.
	expect(t, admin, "DELETE", "/customers/1", "", 204)
	again := register(t, api, nina)
	expectAs(t, api, buyer, "GET", "/store/me", "", 401)
	expectAs(t, api, again, "GET", "/store/me", "", 200)
}

// ---------- pesanan di back office ----------

// R1, R2, R3: dua orang mengubah pesanan yang sama di saat yang sama.
func TestOrderStatusRace(t *testing.T) {
	admin, api, _, buyer := setupShop(t)
	status := func(id int64, s string) int {
		c, _ := do(t, admin, "PUT", fmt.Sprintf("/orders/%d/status", id), `{"status":"`+s+`"}`)
		return c
	}
	order := func() int64 {
		return decode[Order](t, expectAs(t, api, buyer, "POST", "/store/orders", `{"items":[{"book_id":1,"quantity":2}]}`, 201)).ID
	}
	for range 10 {
		id := order()
		got := together(2, func(i int) int {
			if i == 0 {
				return status(id, orderPaid)
			}
			c, _ := doAs(t, api, buyer, "POST", fmt.Sprintf("/store/orders/%d/cancel", id), "")
			return c
		})
		o := decode[Order](t, expect(t, admin, "GET", fmt.Sprintf("/orders/%d", id), "", 200))
		want := map[string]int{orderPaid: 3, orderCancelled: 5}[o.Status]
		if got[200] != 1 || got[409] != 1 || stock(t, admin, "1") != want {
			t.Errorf("bayar dan batal: %v, status %s, stok %d", got, o.Status, stock(t, admin, "1"))
		}
		if o.Status == orderPaid { // R3
			if got := together(4, func(int) int { return status(id, orderCancelled) }); got[200] != 1 || got[409] != 3 || stock(t, admin, "1") != 5 {
				t.Errorf("batal bersamaan: %v, stok %d", got, stock(t, admin, "1"))
			}
		}
	}
	id := order()
	if got := together(4, func(int) int { return status(id, orderPaid) }); got[200] != 1 || got[409] != 3 { // R2
		t.Errorf("bayar bersamaan: %v", got)
	}
}

// R4 sampai R8: isi status, dan pencarian.
func TestOrderAdminEdges(t *testing.T) {
	admin, api, _, buyer := setupShop(t)
	expect(t, admin, "PUT", "/books/1", `{"title":"Bumi","author":"Tere Liye","price":1000,"stock":50}`, 200)
	for _, name := range []string{"Ibu Ratna", "100% Kantor", "A_B", "Ibu Sari", "Ibu Tini"} {
		expectAs(t, api, buyer, "POST", "/store/orders", fmt.Sprintf(`{"items":[{"book_id":1,"quantity":1}],"name":%q}`, name), 201)
	}
	for _, body := range []string{`{}`, `{"status":""}`, `{"status":null}`, `{"status":"DIPROSES"}`, `{"status":"Diproses"}`} {
		expect(t, admin, "PUT", "/orders/1/status", body, 400)
	}
	expect(t, admin, "PUT", "/orders/1/status", `{"status":"menunggu_pembayaran"}`, 409)
	expect(t, admin, "PUT", "/orders/1/status", `{"status":" diproses "}`, 200)
	expect(t, admin, "PUT", "/orders/1/status", `{"status":"diproses"}`, 409)
	for query, want := range map[string]string{
		"q=ratna": "1", "q=%25": "2", "q=_": "3", "q=ibu": "5,4,1", "q=ibu&status=menunggu_pembayaran": "5,4",
		"q=ibu&limit=1&page=2": "4", "q=ibu&limit=1&page=4": "", "q=nina": "5,4,3,2,1",
	} {
		l := decode[List[Order]](t, expect(t, admin, "GET", "/orders?"+query, "", 200))
		var ids []string
		for _, o := range l.Data {
			ids = append(ids, fmt.Sprint(o.ID))
		}
		if got := strings.Join(ids, ","); got != want {
			t.Errorf("%s = %s, want %s", query, got, want)
		}
		if strings.Contains(query, "limit=1") && l.Meta.Total != 3 {
			t.Errorf("%s: total = %d, want 3", query, l.Meta.Total)
		}
	}
}

// A1, A2: menunggu keputusan aturan. Tanpa admin, tidak ada lagi yang bisa mengubah data.
func TestLastAdmin(t *testing.T) {
	t.Skip("aturannya belum diputuskan")
	h, db := setup(t)
	expect(t, h, "POST", "/users", andi, 201)
	expect(t, h, "POST", "/users", budi, 201)
	token := login(t, h, "andi@toko.id", "rahasia123")
	demote, _ := doAs(t, h, token, "PUT", "/users/1", `{"name":"Andi","email":"andi@toko.id","role":"staff"}`)
	db.Exec(context.Background(), "UPDATE users SET role = 'admin' WHERE id = 1")
	remove, _ := doAs(t, h, token, "DELETE", "/users/1", "")
	if demote != 409 || remove != 409 {
		t.Errorf("menurunkan = %d, menghapus = %d, want 409", demote, remove)
	}
}

// U6: menunggu keputusan aturan. Nama dan judul belum punya batas panjang.
func TestVeryLongText(t *testing.T) {
	t.Skip("aturannya belum diputuskan")
	h, _ := setup(t)
	long := strings.Repeat("a", 900_000)
	for path, body := range map[string]string{
		"/books": `{"title":"` + long + `","author":"A"}`, "/customers": `{"name":"` + long + `"}`,
		"/users": `{"name":"` + long + `","email":"a@b.c","password":"rahasia123","role":"staff"}`, "/auth/register": `{"name":"` + long + `","email":"x@b.c","password":"rahasia123"}`,
	} {
		req, _ := do(t, h, "POST", path, body)
		if req != 400 {
			t.Errorf("%s: %d, want 400", path, req)
		}
	}
}
