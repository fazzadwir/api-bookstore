package main

// CRUD kategori buku. Polanya sama dengan customers.go.

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"` // dibuat server dari name
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CategoryInput struct {
	Name string `json:"name"`
}

func (in *CategoryInput) validate() error {
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "":
		return errors.New("name wajib diisi")
	case utf8.RuneCountInString(in.Name) > 60:
		return errors.New("name maksimal 60 karakter")
	case slugify(in.Name) == "":
		return errors.New("name harus memuat huruf atau angka")
	}
	return nil
}

// slugify mengubah nama menjadi bentuk yang enak dipakai di URL: "Fiksi & Sejarah" -> "fiksi-sejarah".
func slugify(name string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, "-")
}

const categoryColumns = "id, name, slug, created_at, updated_at"

func scanCategory(row pgx.Row) (Category, error) {
	var c Category
	err := row.Scan(&c.ID, &c.Name, &c.Slug, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func writeCategoryError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "category not found")
	case isUniqueViolation(err):
		writeError(w, http.StatusConflict, "kategori sudah ada")
	case isForeignKeyViolation(err):
		writeError(w, http.StatusConflict, "kategori masih dipakai buku")
	default:
		serverError(w, err)
	}
}

func registerCategoryRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// GET /categories?page=1&limit=10
	mux.HandleFunc("GET /categories", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		if err := db.QueryRow(r.Context(), "SELECT COUNT(*) FROM categories").Scan(&page.Total); err != nil {
			serverError(w, err)
			return
		}

		rows, err := db.Query(r.Context(),
			"SELECT "+categoryColumns+" FROM categories ORDER BY id LIMIT $1 OFFSET $2",
			page.Limit, page.Offset())
		if err != nil {
			serverError(w, err)
			return
		}
		defer rows.Close()

		categories := []Category{}
		for rows.Next() {
			c, err := scanCategory(rows)
			if err != nil {
				serverError(w, err)
				return
			}
			categories = append(categories, c)
		}
		if err := rows.Err(); err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, List[Category]{Data: categories, Meta: page})
	})

	// GET /categories/{id}
	mux.HandleFunc("GET /categories/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		c, err := scanCategory(db.QueryRow(r.Context(),
			"SELECT "+categoryColumns+" FROM categories WHERE id = $1", id))
		if err != nil {
			writeCategoryError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, c)
	})

	// POST /categories
	mux.HandleFunc("POST /categories", func(w http.ResponseWriter, r *http.Request) {
		var in CategoryInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := in.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		c, err := scanCategory(db.QueryRow(r.Context(),
			"INSERT INTO categories (name, slug) VALUES ($1, $2) RETURNING "+categoryColumns,
			in.Name, slugify(in.Name)))
		if err != nil {
			writeCategoryError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, c)
	})

	// PUT /categories/{id}
	mux.HandleFunc("PUT /categories/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		var in CategoryInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := in.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		c, err := scanCategory(db.QueryRow(r.Context(),
			"UPDATE categories SET name = $1, slug = $2, updated_at = now() WHERE id = $3 RETURNING "+categoryColumns,
			in.Name, slugify(in.Name), id))
		if err != nil {
			writeCategoryError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, c)
	})

	// DELETE /categories/{id}
	mux.HandleFunc("DELETE /categories/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		tag, err := db.Exec(r.Context(), "DELETE FROM categories WHERE id = $1", id)
		if err != nil {
			writeCategoryError(w, err)
			return
		}
		if tag.RowsAffected() == 0 {
			writeError(w, http.StatusNotFound, "category not found")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})
}
