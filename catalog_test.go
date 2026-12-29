package main

// Test katalog lengkap: data buku, kategori, pencarian, dan cover.
// Butuh TEST_DATABASE_URL seperti api_test.go, kecuali TestNormalizeISBN dan TestSlugify.

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func picture(t *testing.T, format string, w, h int) string {
	t.Helper()
	var buf bytes.Buffer
	img := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.White, color.Black})
	var err error
	switch format {
	case "png":
		err = png.Encode(&buf, img)
	case "jpeg":
		err = jpeg.Encode(&buf, img, nil)
	case "gif":
		err = gif.Encode(&buf, img, nil)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func uploads(t *testing.T) []string {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(os.Getenv("COVER_DIR"), "*"))
	return files
}

func titles(l List[Book]) string {
	var s []string
	for _, b := range l.Data {
		s = append(s, b.Title)
	}
	return strings.Join(s, ",")
}

func TestBookDetails(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/categories", `{"name":"Novel"}`, 201)

	// Client lama hanya mengirim empat field. Field baru mendapat nilai awal.
	old := decode[Book](t, expect(t, h, "POST", "/books", buku, 201))
	if old.Status != "published" || old.Category != nil || old.CoverURL != nil || old.Pages != nil {
		t.Errorf("nilai awal salah: %+v", old)
	}

	full := `{"title":"T","author":"A","price":1,"stock":1,"isbn":"978-0-306-40615-7","publisher":" P ","published_year":2020,
		"pages":100,"language":"Indonesia","description":"D","category_id":1,"status":"draft"}`
	b := decode[Book](t, expect(t, h, "POST", "/books", full, 201))
	if b.ISBN != "9780306406157" || b.Publisher != "P" || *b.PublishedYear != 2020 || *b.Pages != 100 ||
		b.Status != "draft" || b.Category == nil || b.Category.Slug != "novel" {
		t.Errorf("buku lengkap = %+v", b)
	}
	expect(t, h, "POST", "/books", full, 409) // ISBN kembar

	// Edit dari client lama tidak boleh menghapus data lengkapnya.
	path := fmt.Sprintf("/books/%d", b.ID)
	b = decode[Book](t, expect(t, h, "PUT", path, `{"title":"Baru","author":"A","price":2,"stock":2}`, 200))
	if b.Title != "Baru" || b.Description != "D" || b.Category == nil || *b.Pages != 100 || b.Status != "draft" || b.ISBN == "" {
		t.Errorf("edit empat field mengubah data lain: %+v", b)
	}

	// null dan teks kosong benar-benar mengosongkan.
	b = decode[Book](t, expect(t, h, "PUT", path, `{"title":"T","author":"A","price":1,"stock":1,
		"isbn":"","pages":null,"published_year":null,"category_id":null,"description":null}`, 200))
	if b.ISBN != "" || b.Pages != nil || b.PublishedYear != nil || b.Category != nil || b.Description != "" {
		t.Errorf("tidak dikosongkan: %+v", b)
	}
	if got := decode[Book](t, expect(t, h, "GET", path, "", 200)); got.Category != nil || got.Status != "draft" {
		t.Errorf("GET setelah PUT = %+v", got)
	}
}

func TestBookDetailsValidation(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/books", buku, 201)
	for _, extra := range []string{
		`"isbn":"123"`, `"isbn":"9780306406158"`, `"published_year":999`, `"published_year":9999`,
		`"pages":0`, `"status":"lain"`, `"status":null`, `"category_id":99`, `"category_id":0`, `"pages":"seratus"`,
		`"description":"` + strings.Repeat("é", 5001) + `"`,
	} {
		body := `{"title":"T","author":"A","price":1,"stock":1,` + extra + `}`
		expect(t, h, "POST", "/books", body, 400)
		expect(t, h, "PUT", "/books/1", body, 400)
	}
	expect(t, h, "POST", "/books", `{"title":"T","author":"A","description":"`+strings.Repeat("é", 5000)+`"}`, 201)
}

func TestBooksSearch(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/categories", `{"name":"Novel"}`, 201)
	for _, b := range []string{
		`"title":"Bumi","author":"Tere Liye","price":300,"category_id":1`,
		`"title":"Laskar Pelangi","author":"Andrea Hirata","price":100,"category_id":1,"isbn":"9780306406157"`,
		`"title":"diskon 50%","author":"X_Y","price":200,"status":"draft"`,
	} {
		expect(t, h, "POST", "/books", "{"+b+"}", 201)
	}
	for query, want := range map[string]string{
		"":                              "Bumi,Laskar Pelangi,diskon 50%",
		"?q=ANDREA":                     "Laskar Pelangi",
		"?q=978-0-306-40615-7":          "Laskar Pelangi",
		"?q=9780306":                    "Laskar Pelangi",
		"?q=%25":                        "diskon 50%", // % dicari sebagai huruf biasa
		"?q=_":                          "diskon 50%",
		"?q=%5C":                        "",
		"?q='%20OR%201=1":               "",
		"?category_id=1":                "Bumi,Laskar Pelangi",
		"?category_id=9":                "",
		"?status=draft":                 "diskon 50%",
		"?sort=price_asc":               "Laskar Pelangi,diskon 50%,Bumi",
		"?sort=price_desc":              "Bumi,diskon 50%,Laskar Pelangi",
		"?sort=newest":                  "diskon 50%,Laskar Pelangi,Bumi",
		"?sort=title":                   "Bumi,diskon 50%,Laskar Pelangi",
		"?category_id=1&sort=price_asc": "Laskar Pelangi,Bumi",
	} {
		l := decode[List[Book]](t, expect(t, h, "GET", "/books"+query, "", 200))
		if titles(l) != want || l.Meta.Total != len(l.Data) {
			t.Errorf("GET /books%s = %q (total %d), want %q", query, titles(l), l.Meta.Total, want)
		}
	}
	// total menghitung hasil filter, bukan isi halaman.
	if l := decode[List[Book]](t, expect(t, h, "GET", "/books?category_id=1&limit=1&page=2", "", 200)); l.Meta.Total != 2 || titles(l) != "Laskar Pelangi" {
		t.Errorf("halaman 2 = %+v", l)
	}
	for _, query := range []string{"sort=price%3BDROP", "sort=PRICE_ASC", "status=lain", "category_id=x", "category_id=0"} {
		expect(t, h, "GET", "/books?"+query, "", 400)
	}
}

func TestCategoriesCRUD(t *testing.T) {
	h, _ := setup(t)
	c := decode[Category](t, expect(t, h, "POST", "/categories", `{"name":" Fiksi & Sejarah "}`, 201))
	if c.Name != "Fiksi & Sejarah" || c.Slug != "fiksi-sejarah" {
		t.Errorf("kategori = %+v", c)
	}
	expect(t, h, "POST", "/categories", `{"name":"FIKSI SEJARAH"}`, 409) // slug sama
	for _, name := range []string{"", "!!!", strings.Repeat("a", 61)} {
		expect(t, h, "POST", "/categories", fmt.Sprintf(`{"name":%q}`, name), 400)
	}
	expect(t, h, "POST", "/categories", `{rusak`, 400)
	second := decode[Category](t, expect(t, h, "POST", "/categories", `{"name":"Novel"}`, 201))
	path := fmt.Sprintf("/categories/%d", second.ID) // bukan 2: insert yang gagal ikut memakai nomor
	expect(t, h, "PUT", path, `{"name":"Fiksi Sejarah"}`, 409)
	expect(t, h, "PUT", path, `{"name":"Roman"}`, 200)
	expect(t, h, "PUT", "/categories/99", `{"name":"X"}`, 404)
	if l := decode[List[Category]](t, expect(t, h, "GET", "/categories", "", 200)); l.Meta.Total != 2 || l.Data[1].Slug != "roman" {
		t.Errorf("list = %+v", l)
	}

	// Kategori yang masih dipakai tidak bisa dihapus.
	expect(t, h, "POST", "/books", `{"title":"T","author":"A","category_id":1}`, 201)
	expect(t, h, "DELETE", "/categories/1", "", 409)
	expect(t, h, "DELETE", "/books/1", "", 204)
	expect(t, h, "DELETE", "/categories/1", "", 204)
	expect(t, h, "DELETE", "/categories/1", "", 404)
	expect(t, h, "GET", "/categories/1", "", 404)
	expect(t, h, "GET", "/categories/x", "", 400)
}

func TestCover(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/books", buku, 201)

	jpg, pngData := picture(t, "jpeg", 40, 60), picture(t, "png", 40, 60)
	b := decode[Book](t, expect(t, h, "PUT", "/books/1/cover", jpg, 200))
	if b.CoverURL == nil || !strings.HasSuffix(*b.CoverURL, ".jpg") {
		t.Fatalf("cover_url = %+v", b)
	}
	first := *b.CoverURL
	if got := expect(t, h, "GET", first, "", 200); got != jpg {
		t.Error("gambar yang tampil berbeda dari yang diunggah")
	}

	// Mengganti cover: alamat baru, file lama terhapus.
	b = decode[Book](t, expect(t, h, "PUT", "/books/1/cover", pngData, 200))
	if *b.CoverURL == first || !strings.HasSuffix(*b.CoverURL, ".png") || len(uploads(t)) != 1 {
		t.Errorf("setelah diganti: %s, file %v", *b.CoverURL, uploads(t))
	}
	expect(t, h, "GET", first, "", 404)

	// Upload yang ditolak tidak mengubah cover yang ada.
	expect(t, h, "PUT", "/books/1/cover", "bukan gambar", 415)
	expect(t, h, "PUT", "/books/1/cover", "", 415)
	expect(t, h, "PUT", "/books/1/cover", picture(t, "gif", 4, 4), 415)
	expect(t, h, "PUT", "/books/1/cover", jpg+strings.Repeat("x", maxCoverBytes), 413)
	expect(t, h, "PUT", "/books/1/cover", picture(t, "png", maxCoverSide+1, 1), 400)
	expect(t, h, "PUT", "/books/1/cover", hugePNG(), 400)
	expect(t, h, "PUT", "/books/99/cover", jpg, 404)
	expect(t, h, "PUT", "/books/x/cover", jpg, 400)
	if now := decode[Book](t, expect(t, h, "GET", "/books/1", "", 200)); *now.CoverURL != *b.CoverURL || len(uploads(t)) != 1 {
		t.Errorf("cover berubah setelah upload ditolak: %v, file %v", *now.CoverURL, uploads(t))
	}
	// Mengubah data buku tidak menghapus cover.
	if now := decode[Book](t, expect(t, h, "PUT", "/books/1", buku, 200)); now.CoverURL == nil {
		t.Error("cover hilang setelah PUT")
	}

	expect(t, h, "DELETE", "/books/1/cover", "", 204)
	expect(t, h, "DELETE", "/books/1/cover", "", 204)
	expect(t, h, "DELETE", "/books/99/cover", "", 404)
	expect(t, h, "GET", *b.CoverURL, "", 404)

	// Menghapus buku ikut menghapus file cover-nya.
	expect(t, h, "PUT", "/books/1/cover", jpg, 200)
	expect(t, h, "DELETE", "/books/1", "", 204)
	if len(uploads(t)) != 0 {
		t.Errorf("sisa file: %v", uploads(t))
	}
}

func TestCoverAccess(t *testing.T) {
	h, _ := setup(t)
	expect(t, h, "POST", "/users", budi, 201)
	expect(t, h, "POST", "/books", buku, 201)
	staff := login(t, h, "budi@toko.id", "rahasia123")
	expectAs(t, h, staff, "PUT", "/books/1/cover", picture(t, "png", 4, 4), 403)
	expectAs(t, h, staff, "DELETE", "/books/1/cover", "", 403)
	expectAs(t, h, staff, "POST", "/categories", `{"name":"X"}`, 403)

	// Tidak ada jalan keluar dari folder cover.
	os.WriteFile(filepath.Join(os.Getenv("COVER_DIR"), "rahasia.txt"), []byte("x"), 0o600)
	for _, path := range []string{"/covers/rahasia.txt", "/covers/..%2fgo.mod", "/covers/%2e%2e%2f%2e%2e%2fetc%2fpasswd", "/covers/tidak-ada.png", "/covers/."} {
		if code, body := do(t, h, "GET", path, ""); code == 200 {
			t.Errorf("GET %s = 200: %.40s", path, body)
		}
	}
}

func TestResetCatalog(t *testing.T) {
	t.Setenv("ALLOW_RESET", "true")
	h, _ := setup(t)
	expect(t, h, "POST", "/books", buku, 201)
	expect(t, h, "PUT", "/books/1/cover", picture(t, "png", 4, 4), 200)
	other := filepath.Join(os.Getenv("COVER_DIR"), "catatan.txt")
	os.WriteFile(other, []byte("x"), 0o600)
	expect(t, h, "POST", "/reset", "", 200)
	if files := uploads(t); !slices.Equal(files, []string{other}) {
		t.Errorf("setelah reset: %v", files)
	}

	// Semua buku contoh lengkap, dan cover-nya bisa dibuka.
	l := decode[List[Book]](t, expect(t, h, "GET", "/books?limit=100", "", 200))
	if len(l.Data) != 20 || l.Data[0].Title != "Laskar Pelangi" || l.Data[19].Title != "Learning Go" {
		t.Fatalf("buku contoh: %d", len(l.Data))
	}
	for _, b := range l.Data {
		if b.Category == nil || b.Description == "" || b.Publisher == "" || b.Pages == nil || b.PublishedYear == nil || b.CoverURL == nil {
			t.Errorf("%s belum lengkap: %+v", b.Title, b)
			continue
		}
		body := expect(t, h, "GET", *b.CoverURL, "", 200)
		if http.DetectContentType([]byte(body)) != "image/png" {
			t.Errorf("%s bukan PNG", *b.CoverURL)
		}
	}
	// Cover contoh tetap ada walau dihapus dari satu buku, karena bagian dari program.
	expect(t, h, "DELETE", "/books/1/cover", "", 204)
	expect(t, h, "GET", *l.Data[0].CoverURL, "", 200)
}

// Skema harus aman dijalankan ulang di database yang sudah berisi data.
func TestSchemaTwice(t *testing.T) {
	h, db := setup(t)
	expect(t, h, "POST", "/books", buku, 201)
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(context.Background(), string(schema)); err != nil {
		t.Fatal(err)
	}
	expect(t, h, "GET", "/books/1", "", 200)
}

func TestNormalizeISBN(t *testing.T) {
	for in, want := range map[string]string{
		"978-0-306-40615-7": "9780306406157", "0-306-40615-2": "0306406152", "080442957x": "080442957X",
		"": "", "9780306406158": "", "0306406153": "", "X804429570": "", "1234567890128": "", "97803064061５7": "", "abc": "",
	} {
		if got, ok := normalizeISBN(in); got != want && ok || ok != (want != "") {
			t.Errorf("normalizeISBN(%q) = %q, %v", in, got, ok)
		}
	}
}

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{"Fantasi & Fiksi Ilmiah": "fantasi-fiksi-ilmiah", " C++ ": "c", "Anak 5 Tahun": "anak-5-tahun", "!!!": ""} {
		if got := slugify(in); got != want {
			t.Errorf("slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

// hugePNG mengaku berukuran 60000 x 60000 piksel, padahal file-nya kecil. Bila server membukanya
// penuh, memorinya habis.
func hugePNG() string {
	ihdr := []byte("IHDR")
	ihdr = binary.BigEndian.AppendUint32(ihdr, 60000)
	ihdr = binary.BigEndian.AppendUint32(ihdr, 60000)
	ihdr = append(ihdr, 8, 2, 0, 0, 0)
	b := append([]byte("\x89PNG\r\n\x1a\n"), 0, 0, 0, 13)
	b = append(b, ihdr...)
	return string(binary.BigEndian.AppendUint32(b, crc32.ChecksumIEEE(ihdr)))
}
