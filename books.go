package main

// CRUD buku. File ini adalah contoh lengkap pertama: customers.go dan users.go
// memakai pola yang persis sama. Baca file ini dulu.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Book adalah bentuk data buku di response JSON.
type Book struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Price     int64     `json:"price"` // rupiah, tanpa desimal
	Stock     int       `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BookInput adalah data yang dikirim client saat create dan update.
type BookInput struct {
	Title  string `json:"title"`
	Author string `json:"author"`
	Price  int64  `json:"price"`
	Stock  int    `json:"stock"`
}

func (in *BookInput) validate() error {
	in.Title = strings.TrimSpace(in.Title)
	in.Author = strings.TrimSpace(in.Author)
	switch {
	case in.Title == "":
		return errors.New("title wajib diisi")
	case in.Author == "":
		return errors.New("author wajib diisi")
	case in.Price < 0:
		return errors.New("price tidak boleh negatif")
	case in.Stock < 0:
		return errors.New("stock tidak boleh negatif")
	}
	return nil
}

// Kolom yang selalu diambil, urutannya harus sama dengan scanBook.
const bookColumns = "id, title, author, price, stock, created_at, updated_at"

func scanBook(row pgx.Row) (Book, error) {
	var b Book
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.Price, &b.Stock, &b.CreatedAt, &b.UpdatedAt)
	return b, err
}

func registerBookRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// GET /books?page=1&limit=10
	mux.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		if err := db.QueryRow(r.Context(), "SELECT COUNT(*) FROM books").Scan(&page.Total); err != nil {
			serverError(w, err)
			return
		}

		rows, err := db.Query(r.Context(),
			"SELECT "+bookColumns+" FROM books ORDER BY id LIMIT $1 OFFSET $2",
			page.Limit, page.Offset())
		if err != nil {
			serverError(w, err)
			return
		}
		defer rows.Close()

		books := []Book{} // bukan nil, supaya JSON-nya [] dan bukan null
		for rows.Next() {
			b, err := scanBook(rows)
			if err != nil {
				serverError(w, err)
				return
			}
			books = append(books, b)
		}
		if err := rows.Err(); err != nil {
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

		b, err := scanBook(db.QueryRow(r.Context(),
			"SELECT "+bookColumns+" FROM books WHERE id = $1", id))
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "book not found")
			return
		}
		if err != nil {
			serverError(w, err)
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
		if err := in.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		// RETURNING mengembalikan baris yang baru dibuat, termasuk id dan timestamp dari DB.
		b, err := scanBook(db.QueryRow(r.Context(),
			`INSERT INTO books (title, author, price, stock)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+bookColumns,
			in.Title, in.Author, in.Price, in.Stock))
		if err != nil {
			serverError(w, err)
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
		if err := in.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		b, err := scanBook(db.QueryRow(r.Context(),
			`UPDATE books
			 SET title = $1, author = $2, price = $3, stock = $4, updated_at = now()
			 WHERE id = $5
			 RETURNING `+bookColumns,
			in.Title, in.Author, in.Price, in.Stock, id))
		if errors.Is(err, pgx.ErrNoRows) { // tidak ada baris yang di-update = id tidak ada
			writeError(w, http.StatusNotFound, "book not found")
			return
		}
		if err != nil {
			serverError(w, err)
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

		tag, err := db.Exec(r.Context(), "DELETE FROM books WHERE id = $1", id)
		if err != nil {
			serverError(w, err)
			return
		}
		if tag.RowsAffected() == 0 {
			writeError(w, http.StatusNotFound, "book not found")
			return
		}

		w.WriteHeader(http.StatusNoContent) // 204: sukses, tanpa body
	})
}
