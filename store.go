package main

// Etalase untuk pembeli. Terbuka tanpa login dan hanya untuk membaca.
//
// Sengaja dipisah dari /books milik back office. Bentuk datanya juga punya struct sendiri, jadi
// field internal yang nanti ditambahkan ke Book tidak otomatis ikut terbuka untuk umum.

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// StoreBook adalah data buku yang boleh dilihat pembeli: tanpa jumlah stok dan status.
type StoreBook struct {
	ID            int64         `json:"id"`
	Title         string        `json:"title"`
	Author        string        `json:"author"`
	Price         int64         `json:"price"`
	Available     bool          `json:"available"` // false = habis
	ISBN          string        `json:"isbn"`
	Publisher     string        `json:"publisher"`
	PublishedYear *int          `json:"published_year"`
	Pages         *int          `json:"pages"`
	Language      string        `json:"language"`
	Description   string        `json:"description"`
	Category      *BookCategory `json:"category"`
	CoverURL      *string       `json:"cover_url"`
}

func toStoreBook(b Book) StoreBook {
	return StoreBook{
		ID: b.ID, Title: b.Title, Author: b.Author, Price: b.Price, Available: b.Stock > 0,
		ISBN: b.ISBN, Publisher: b.Publisher, PublishedYear: b.PublishedYear, Pages: b.Pages,
		Language: b.Language, Description: b.Description, Category: b.Category, CoverURL: b.CoverURL,
	}
}

// StoreCategory adalah kategori di menu toko.
type StoreCategory struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	BookCount int    `json:"book_count"` // hanya buku yang tampil
}

// parseStoreFilter membaca ?q=&category=&in_stock=&sort= dari pembeli.
// Status selalu "published" dan tidak bisa diubah lewat URL.
func parseStoreFilter(r *http.Request) (bookFilter, error) {
	q := r.URL.Query()
	f := bookFilter{
		pattern:      searchPattern(q.Get("q")),
		status:       "published",
		categorySlug: cleanText(q.Get("category")),
	}

	switch q.Get("in_stock") {
	case "", "false":
	case "true":
		f.inStock = true
	default:
		return f, errors.New("in_stock harus true atau false")
	}

	sort := q.Get("sort")
	if sort == "" {
		sort = "newest" // toko menampilkan yang terbaru dulu
	}
	orderBy, ok := bookSorts[sort]
	if !ok || sort == "id" { // urutan id hanya berguna untuk back office
		return f, errors.New("sort harus newest, title, price_asc, atau price_desc")
	}
	f.orderBy = orderBy
	return f, nil
}

func registerStoreRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// GET /store/books?page=1&limit=10&q=andrea&category=novel&in_stock=true&sort=price_asc
	mux.HandleFunc("GET /store/books", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		f, err := parseStoreFilter(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		books, err := listBooks(r.Context(), db, f, &page)
		if err != nil {
			serverError(w, err)
			return
		}
		data := make([]StoreBook, len(books))
		for i, b := range books {
			data[i] = toStoreBook(b)
		}
		writeJSON(w, http.StatusOK, List[StoreBook]{Data: data, Meta: page})
	})

	// GET /store/books/{id}
	mux.HandleFunc("GET /store/books/{id}", func(w http.ResponseWriter, r *http.Request) {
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
		// Draft dibalas sama persis dengan buku yang tidak ada, supaya keberadaannya tidak bocor.
		if b.Status != "published" {
			writeError(w, http.StatusNotFound, "book not found")
			return
		}
		writeJSON(w, http.StatusOK, toStoreBook(b))
	})

	// GET /store/categories: hanya kategori yang punya buku tampil, urut nama.
	mux.HandleFunc("GET /store/categories", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		err = db.QueryRow(r.Context(),
			"SELECT COUNT(DISTINCT category_id) FROM books WHERE status = 'published'").Scan(&page.Total)
		if err != nil {
			serverError(w, err)
			return
		}
		rows, err := db.Query(r.Context(),
			`SELECT c.id, c.name, c.slug, COUNT(*)
			 FROM categories c JOIN books b ON b.category_id = c.id AND b.status = 'published'
			 GROUP BY c.id
			 ORDER BY lower(c.name), c.id LIMIT $1 OFFSET $2`, page.Limit, page.Offset())
		if err != nil {
			serverError(w, err)
			return
		}
		defer rows.Close()

		categories := []StoreCategory{}
		for rows.Next() {
			var c StoreCategory
			if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.BookCount); err != nil {
				serverError(w, err)
				return
			}
			categories = append(categories, c)
		}
		if err := rows.Err(); err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, List[StoreCategory]{Data: categories, Meta: page})
	})
}
