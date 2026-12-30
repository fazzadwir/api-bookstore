package main

// CRUD customer (pembeli). File ini contoh CRUD yang paling sederhana. Baca file ini dulu:
// categories.go, users.go, dan books.go memakai pola yang sama dengan beberapa tambahan.

import (
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Customer struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Address string `json:"address"`

	// HasAccount = pembeli mendaftar sendiri dan bisa login (store_auth.go).
	HasAccount bool `json:"has_account"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CustomerInput struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Address string `json:"address"`
}

func (in *CustomerInput) validate() error {
	in.Name = trimText(in.Name)
	in.Email = trimText(in.Email)
	in.Phone = trimText(in.Phone)
	in.Address = trimText(in.Address)
	switch {
	case in.Name == "":
		return errors.New("name wajib diisi")
	case tooLong(in.Name, maxName):
		return errors.New("name maksimal 100 karakter")
	case tooLong(in.Phone, maxPhone):
		return errors.New("phone maksimal 25 karakter")
	case tooLong(in.Address, maxAddress):
		return errors.New("address maksimal 500 karakter")
	case in.Email != "" && !validEmail(in.Email): // email opsional, tapi kalau diisi harus valid
		return errors.New("email tidak valid")
	}
	return nil
}

const customerColumns = "id, name, email, phone, address, password_hash <> '', created_at, updated_at"

func scanCustomer(row pgx.Row) (Customer, error) {
	var c Customer
	err := row.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Address, &c.HasAccount, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

func registerCustomerRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// GET /customers?page=1&limit=10
	mux.HandleFunc("GET /customers", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := db.QueryRow(r.Context(), "SELECT COUNT(*) FROM customers").Scan(&page.Total); err != nil {
			serverError(w, err)
			return
		}

		rows, err := db.Query(r.Context(),
			"SELECT "+customerColumns+" FROM customers ORDER BY id LIMIT $1 OFFSET $2",
			page.Limit, page.Offset())
		if err != nil {
			serverError(w, err)
			return
		}
		defer rows.Close()

		customers := []Customer{}
		for rows.Next() {
			c, err := scanCustomer(rows)
			if err != nil {
				serverError(w, err)
				return
			}
			customers = append(customers, c)
		}
		if err := rows.Err(); err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, List[Customer]{Data: customers, Meta: page})
	})

	// GET /customers/{id}
	mux.HandleFunc("GET /customers/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		c, err := scanCustomer(db.QueryRow(r.Context(),
			"SELECT "+customerColumns+" FROM customers WHERE id = $1", id))
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "customer not found")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, c)
	})

	// POST /customers
	mux.HandleFunc("POST /customers", func(w http.ResponseWriter, r *http.Request) {
		var in CustomerInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := in.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		c, err := scanCustomer(db.QueryRow(r.Context(),
			`INSERT INTO customers (name, email, phone, address)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+customerColumns,
			in.Name, in.Email, in.Phone, in.Address))
		if err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, c)
	})

	// PUT /customers/{id}
	mux.HandleFunc("PUT /customers/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		var in CustomerInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := in.validate(); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		c, err := scanCustomer(db.QueryRow(r.Context(),
			`UPDATE customers
			 SET name = $1, email = $2, phone = $3, address = $4, updated_at = now()
			 WHERE id = $5
			 RETURNING `+customerColumns,
			in.Name, in.Email, in.Phone, in.Address, id))
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "customer not found")
			return
		}
		// Dua aturan ini hanya berlaku untuk customer yang punya akun, dan dijaga database (schema.sql).
		if isCheckViolation(err) {
			writeError(w, http.StatusBadRequest, "email wajib diisi, karena customer ini punya akun")
			return
		}
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "email sudah dipakai akun lain")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, c)
	})

	// DELETE /customers/{id}
	mux.HandleFunc("DELETE /customers/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		tag, err := db.Exec(r.Context(), "DELETE FROM customers WHERE id = $1", id)
		if isForeignKeyViolation(err) {
			writeError(w, http.StatusConflict, "customer punya pesanan, jadi tidak bisa dihapus")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}
		if tag.RowsAffected() == 0 {
			writeError(w, http.StatusNotFound, "customer not found")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})
}
