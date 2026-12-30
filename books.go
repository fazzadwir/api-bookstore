package main

// CRUD buku. Polanya sama dengan customers.go, ditambah kategori, pencarian, dan transaksi.
// Cover buku ada di covers.go, dan pengecekan ISBN di isbn.go.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Batas harga dan stok. Kolom stock hanya memuat sampai sekitar 2 miliar, dan total pesanan
// (50 buku x 99 eksemplar x harga) tidak boleh meluap.
const (
	maxPrice = 1_000_000_000
	maxStock = 1_000_000_000
)

// Book adalah bentuk data buku di response JSON. Pointer dipakai untuk nilai yang boleh null.
type Book struct {
	ID            int64         `json:"id"`
	Title         string        `json:"title"`
	Author        string        `json:"author"`
	Price         int64         `json:"price"` // rupiah, tanpa desimal
	Stock         int           `json:"stock"`
	ISBN          string        `json:"isbn"` // tanpa tanda hubung
	Publisher     string        `json:"publisher"`
	PublishedYear *int          `json:"published_year"`
	Pages         *int          `json:"pages"`
	Language      string        `json:"language"`
	Description   string        `json:"description"`
	Category      *BookCategory `json:"category"`
	Status        string        `json:"status"`    // draft = belum tampil untuk pembeli
	CoverURL      *string       `json:"cover_url"` // null = belum ada cover
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`

	categoryID *int64 // huruf kecil di depan: tidak ikut ke JSON
}

// BookCategory adalah ringkasan kategori di dalam data buku.
type BookCategory struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// BookInput adalah data yang dikirim client saat create dan update.
//
// Tiga field pertama selalu dipakai. Field Optional yang tidak dikirim dibiarkan seperti semula, jadi
// client yang tidak mengenal deskripsi atau kategori tidak menghapusnya.
type BookInput struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Price  int64  `json:"price"`

	// Stok tidak ikut diubah bila tidak dikirim. Form edit bisa terbuka lama, dan mengirim balik angka
	// yang dilihat saat dibuka akan menghapus pengurangan stok dari pesanan yang masuk sementara itu.
	Stock Optional[int] `json:"stock"`

	ISBN          Optional[string] `json:"isbn"`
	Publisher     Optional[string] `json:"publisher"`
	PublishedYear Optional[int]    `json:"published_year"`
	Pages         Optional[int]    `json:"pages"`
	Language      Optional[string] `json:"language"`
	Description   Optional[string] `json:"description"`
	CategoryID    Optional[int64]  `json:"category_id"`
	Status        Optional[string] `json:"status"`
}

// apply memasukkan isi input ke buku, lalu memeriksa hasilnya.
func (in *BookInput) apply(b *Book) error {
	b.Title = trimText(in.Title)
	b.Author = trimText(in.Author)
	b.Price = in.Price
	if in.Stock.Value != nil {
		b.Stock = *in.Stock.Value
	}

	setText := func(dst *string, o Optional[string]) {
		if !o.Set {
			return
		}
		*dst = "" // null sama dengan dikosongkan
		if o.Value != nil {
			*dst = trimText(*o.Value)
		}
	}
	setText(&b.ISBN, in.ISBN)
	setText(&b.Publisher, in.Publisher)
	setText(&b.Language, in.Language)
	setText(&b.Description, in.Description)
	setText(&b.Status, in.Status)
	if in.PublishedYear.Set {
		b.PublishedYear = in.PublishedYear.Value
	}
	if in.Pages.Set {
		b.Pages = in.Pages.Value
	}
	if in.CategoryID.Set {
		b.categoryID = in.CategoryID.Value
	}

	maxYear := time.Now().Year() + 1 // buku pre-order boleh terbit tahun depan
	switch {
	case b.Title == "":
		return errors.New("title wajib diisi")
	case b.Author == "":
		return errors.New("author wajib diisi")
	case tooLong(b.Title, maxTitle):
		return errors.New("title maksimal 200 karakter")
	case tooLong(b.Author, maxTitle):
		return errors.New("author maksimal 200 karakter")
	case tooLong(b.Publisher, maxTitle):
		return errors.New("publisher maksimal 200 karakter")
	case tooLong(b.Language, 50):
		return errors.New("language maksimal 50 karakter")
	case b.Price < 0:
		return errors.New("price tidak boleh negatif")
	case b.Price > maxPrice:
		return errors.New("price maksimal 1000000000")
	case b.Stock < 0:
		return errors.New("stock tidak boleh negatif")
	case b.Stock > maxStock:
		return errors.New("stock maksimal 1000000000")
	case b.PublishedYear != nil && (*b.PublishedYear < 1000 || *b.PublishedYear > maxYear):
		return errors.New("published_year harus antara 1000 dan tahun depan")
	case b.Pages != nil && (*b.Pages < 1 || *b.Pages > 100_000):
		return errors.New("pages harus antara 1 dan 100000")
	case tooLong(b.Description, 5000):
		return errors.New("description maksimal 5000 karakter")
	case b.Status != "draft" && b.Status != "published":
		return errors.New("status harus draft atau published")
	}
	if b.ISBN != "" {
		isbn, ok := normalizeISBN(b.ISBN)
		if !ok {
			return errors.New("isbn harus 10 atau 13 digit yang valid")
		}
		b.ISBN = isbn
	}
	return nil
}

// Kolom yang selalu diambil, urutannya harus sama dengan scanBook. b = books, c = categories.
const bookColumns = `b.id, b.title, b.author, b.price, b.stock, b.isbn, b.publisher, b.published_year,
	b.pages, b.language, b.description, b.status, b.cover, b.created_at, b.updated_at, c.id, c.name, c.slug`

// LEFT JOIN: buku tanpa kategori tetap ikut, dengan kolom c.* bernilai NULL.
const bookFrom = ` FROM books b LEFT JOIN categories c ON c.id = b.category_id`

func scanBook(row pgx.Row) (Book, error) {
	var b Book
	var cover string
	var name, slug *string
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.Price, &b.Stock, &b.ISBN, &b.Publisher, &b.PublishedYear,
		&b.Pages, &b.Language, &b.Description, &b.Status, &cover, &b.CreatedAt, &b.UpdatedAt,
		&b.categoryID, &name, &slug)
	if err != nil {
		return Book{}, err
	}
	if b.categoryID != nil {
		b.Category = &BookCategory{ID: *b.categoryID, Name: *name, Slug: *slug}
	}
	if cover != "" {
		url := "/covers/" + cover
		b.CoverURL = &url
	}
	return b, nil
}

// listBooks mengambil satu halaman buku sesuai filter, dan mengisi page.Total.
// Dipakai back office (GET /books) dan etalase pembeli (GET /store/books).
func listBooks(ctx context.Context, db *pgxpool.Pool, f bookFilter, page *Page) ([]Book, error) {
	// Filter yang kosong selalu bernilai benar, jadi satu query cukup untuk semua kombinasi.
	const where = ` WHERE ($1::text = '' OR b.title ILIKE $1 OR b.author ILIKE $1 OR b.isbn ILIKE $1)
		AND ($2::bigint = 0 OR b.category_id = $2)
		AND ($3::text = '' OR b.status = $3)
		AND ($4::text = '' OR c.slug = $4)
		AND (NOT $5::boolean OR b.stock > 0)`
	args := []any{f.pattern, f.categoryID, f.status, f.categorySlug, f.inStock}

	if err := db.QueryRow(ctx, "SELECT COUNT(*)"+bookFrom+where, args...).Scan(&page.Total); err != nil {
		return nil, err
	}

	rows, err := db.Query(ctx,
		"SELECT "+bookColumns+bookFrom+where+" ORDER BY "+f.orderBy+" LIMIT $6 OFFSET $7",
		append(args, page.Limit, page.Offset())...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := []Book{} // bukan nil, supaya JSON-nya [] dan bukan null
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, rows.Err()
}

func getBook(ctx context.Context, db *pgxpool.Pool, id int64) (Book, error) {
	return scanBook(db.QueryRow(ctx, "SELECT "+bookColumns+bookFrom+" WHERE b.id = $1", id))
}

// writeBookError mengubah error database menjadi status yang sesuai.
func writeBookError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "book not found")
	case isUniqueViolation(err):
		writeError(w, http.StatusConflict, "isbn sudah dipakai buku lain")
	case isForeignKeyViolation(err):
		writeError(w, http.StatusBadRequest, "category_id tidak ditemukan")
	default:
		serverError(w, err)
	}
}

// Pilihan ?sort=. Nama kolom tidak bisa dikirim sebagai parameter SQL ($1), jadi client hanya
// boleh memilih dari daftar ini. Jangan pernah menempelkan teks dari client ke dalam query.
var bookSorts = map[string]string{
	"":           "b.id",
	"id":         "b.id",
	"newest":     "b.created_at DESC, b.id DESC",
	"title":      "lower(b.title), b.id",
	"price_asc":  "b.price, b.id",
	"price_desc": "b.price DESC, b.id",
}

// bookFilter adalah isi query ?q=&category_id=&status=&sort=.
type bookFilter struct {
	pattern    string // untuk ILIKE, kosong = tanpa pencarian
	categoryID int64  // 0 = semua kategori
	status     string // kosong = semua status
	orderBy    string

	// Hanya dipakai etalase pembeli (store.go).
	categorySlug string // kosong = semua kategori
	inStock      bool   // true = hanya yang stoknya masih ada
}

// searchPattern mengubah kata kunci dari client menjadi pola ILIKE. Kosong = tanpa pencarian.
func searchPattern(s string) string {
	s = trimText(s)
	if s == "" {
		return ""
	}
	if isbn, ok := normalizeISBN(s); ok {
		s = isbn // supaya ISBN dengan tanda hubung tetap ketemu
	}
	// % dan _ punya arti khusus di ILIKE, jadi diberi \ supaya dicari apa adanya.
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s) + "%"
}

func parseBookFilter(r *http.Request) (bookFilter, error) {
	q := r.URL.Query()
	f := bookFilter{pattern: searchPattern(q.Get("q")), status: q.Get("status")}

	if s := q.Get("category_id"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil || id < 1 {
			return f, errors.New("category_id harus bilangan bulat positif")
		}
		f.categoryID = id
	}
	if f.status != "" && f.status != "draft" && f.status != "published" {
		return f, errors.New("status harus draft atau published")
	}
	orderBy, ok := bookSorts[q.Get("sort")]
	if !ok {
		return f, errors.New("sort harus id, newest, title, price_asc, atau price_desc")
	}
	f.orderBy = orderBy
	return f, nil
}

func registerBookRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// GET /books?page=1&limit=10&q=andrea&category_id=1&status=published&sort=price_asc
	mux.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		f, err := parseBookFilter(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		books, err := listBooks(r.Context(), db, f, &page)
		if err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, List[Book]{Data: books, Meta: page})
	})

	// GET /books/{id}
	mux.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		b, err := getBook(r.Context(), db, id)
		if err != nil {
			writeBookError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, b)
	})

	// POST /books
	mux.HandleFunc("POST /books", func(w http.ResponseWriter, r *http.Request) {
		var in BookInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		b := Book{Status: "published"} // nilai awal bila status tidak dikirim
		if err := in.apply(&b); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		// WITH menyimpan hasil INSERT sebagai "b", lalu SELECT menambahkan nama kategorinya.
		b, err := scanBook(db.QueryRow(r.Context(),
			`WITH b AS (
				INSERT INTO books (title, author, price, stock, isbn, publisher, published_year, pages,
					language, description, category_id, status)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
				RETURNING *
			)
			SELECT `+bookColumns+` FROM b LEFT JOIN categories c ON c.id = b.category_id`,
			b.Title, b.Author, b.Price, b.Stock, b.ISBN, b.Publisher, b.PublishedYear, b.Pages,
			b.Language, b.Description, b.categoryID, b.Status))
		if err != nil {
			writeBookError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, b)
	})

	// PUT /books/{id}
	mux.HandleFunc("PUT /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		var in BookInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		// Periksa isian sebelum menyentuh database.
		if err := in.apply(&Book{Status: "published"}); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		b, err := updateBook(r.Context(), db, id, in)
		if err != nil {
			writeBookError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, b)
	})

	// DELETE /books/{id}
	mux.HandleFunc("DELETE /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		var cover string
		err = db.QueryRow(r.Context(), "DELETE FROM books WHERE id = $1 RETURNING cover", id).Scan(&cover)
		if isForeignKeyViolation(err) {
			writeError(w, http.StatusConflict, "buku pernah dipesan, ubah statusnya menjadi draft")
			return
		}
		if err != nil { // tidak ada baris yang terhapus = id tidak ada
			writeBookError(w, err)
			return
		}
		removeCover(cover)

		w.WriteHeader(http.StatusNoContent) // 204: sukses, tanpa body
	})
}

// updateBook membaca buku lama, menimpanya dengan input, lalu menyimpannya. Semuanya dalam satu
// transaksi, dan FOR UPDATE mengunci barisnya supaya dua edit bersamaan tidak saling menimpa.
func updateBook(ctx context.Context, db *pgxpool.Pool, id int64, in BookInput) (Book, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return Book{}, err
	}
	defer tx.Rollback(ctx) // tidak berpengaruh bila Commit sudah berhasil

	b, err := scanBook(tx.QueryRow(ctx, "SELECT "+bookColumns+bookFrom+" WHERE b.id = $1 FOR UPDATE OF b", id))
	if err != nil {
		return Book{}, err
	}
	if err := in.apply(&b); err != nil {
		return Book{}, fmt.Errorf("data buku %d tidak valid: %w", id, err)
	}

	b, err = scanBook(tx.QueryRow(ctx,
		`WITH b AS (
			UPDATE books
			SET title = $1, author = $2, price = $3, stock = $4, isbn = $5, publisher = $6,
				published_year = $7, pages = $8, language = $9, description = $10, category_id = $11,
				status = $12, updated_at = now()
			WHERE id = $13
			RETURNING *
		)
		SELECT `+bookColumns+` FROM b LEFT JOIN categories c ON c.id = b.category_id`,
		b.Title, b.Author, b.Price, b.Stock, b.ISBN, b.Publisher, b.PublishedYear, b.Pages,
		b.Language, b.Description, b.categoryID, b.Status, id))
	if err != nil {
		return Book{}, err
	}
	return b, tx.Commit(ctx)
}
