package main

// CRUD user (staf toko). Pendaftaran sendiri dan login ada di auth.go.
// Polanya sama dengan customers.go, ditambah dua hal:
//   1. password disimpan sebagai hash bcrypt, tidak pernah dikirim balik ke client
//   2. email unik: dicek oleh constraint UNIQUE di database, lalu diubah jadi 409

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// User sengaja TIDAK punya field password/hash, jadi tidak mungkin ikut ter-encode ke JSON.
type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// validate memeriksa input. passwordRequired = true saat create, false saat update.
func (in *UserInput) validate(passwordRequired bool) error {
	in.Name = trimText(in.Name)
	in.Email = strings.ToLower(trimText(in.Email))
	switch {
	case in.Name == "":
		return errors.New("name wajib diisi")
	case tooLong(in.Name, maxName):
		return errors.New("name maksimal 100 karakter")
	case !validEmail(in.Email):
		return errors.New("email tidak valid")
	case in.Role != "admin" && in.Role != "staff":
		return errors.New("role harus admin atau staff")
	case !passwordRequired && in.Password == "":
		return nil
	}
	return validatePassword(in.Password)
}

// validatePassword dipakai untuk password staf dan password pembeli.
func validatePassword(password string) error {
	switch {
	case password == "":
		return errors.New("password wajib diisi")
	case len(password) < 8:
		return errors.New("password minimal 8 karakter")
	case len(password) > 72: // batas maksimum bcrypt
		return errors.New("password maksimal 72 karakter")
	}
	return nil
}

const userColumns = "id, name, email, role, created_at, updated_at"

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

const lastAdminMessage = "harus ada minimal satu admin"

// isLastAdmin bernilai true bila id adalah satu-satunya admin. Tanpa admin, tidak ada lagi yang bisa
// mengubah data atau mengangkat admin baru.
//
// FOR UPDATE mengunci semua baris admin sampai transaksi selesai, supaya dua admin yang saling
// menghapus di saat yang sama tidak sama-sama lolos.
func isLastAdmin(ctx context.Context, tx pgx.Tx, id int64) (last bool, err error) {
	err = tx.QueryRow(ctx,
		`SELECT COUNT(*) = 1 AND COUNT(*) FILTER (WHERE id = $1) = 1
		 FROM (SELECT id FROM users WHERE role = 'admin' ORDER BY id FOR UPDATE) admins`, id).Scan(&last)
	return last, err
}

func registerUserRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// GET /users?page=1&limit=10
	mux.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := db.QueryRow(r.Context(), "SELECT COUNT(*) FROM users").Scan(&page.Total); err != nil {
			serverError(w, err)
			return
		}

		rows, err := db.Query(r.Context(),
			"SELECT "+userColumns+" FROM users ORDER BY id LIMIT $1 OFFSET $2",
			page.Limit, page.Offset())
		if err != nil {
			serverError(w, err)
			return
		}
		defer rows.Close()

		users := []User{}
		for rows.Next() {
			u, err := scanUser(rows)
			if err != nil {
				serverError(w, err)
				return
			}
			users = append(users, u)
		}
		if err := rows.Err(); err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, List[User]{Data: users, Meta: page})
	})

	// GET /users/{id}
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		u, err := scanUser(db.QueryRow(r.Context(),
			"SELECT "+userColumns+" FROM users WHERE id = $1", id))
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusOK, u)
	})

	// POST /users
	mux.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var in UserInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := in.validate(true); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Hash satu arah: password asli tidak bisa didapat kembali dari hash ini.
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			serverError(w, err)
			return
		}

		u, err := scanUser(db.QueryRow(r.Context(),
			`INSERT INTO users (name, email, password_hash, role)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+userColumns,
			in.Name, in.Email, string(hash), in.Role))
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "email sudah dipakai")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		writeJSON(w, http.StatusCreated, u)
	})

	// PUT /users/{id}  (password opsional: kosong = password lama tetap berlaku)
	mux.HandleFunc("PUT /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		var in UserInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := in.validate(false); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		// newHash nil = tidak ganti password. COALESCE di SQL memakai hash lama bila nil.
		// Bila diganti, token_version naik supaya token login yang lama tidak berlaku lagi.
		var newHash *string
		if in.Password != "" {
			h, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
			if err != nil {
				serverError(w, err)
				return
			}
			s := string(h)
			newHash = &s
		}

		tx, err := db.Begin(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		defer tx.Rollback(r.Context()) // tidak berpengaruh bila Commit sudah berhasil
		if in.Role != "admin" {
			last, err := isLastAdmin(r.Context(), tx, id)
			if err != nil {
				serverError(w, err)
				return
			}
			if last {
				writeError(w, http.StatusConflict, lastAdminMessage)
				return
			}
		}

		u, err := scanUser(tx.QueryRow(r.Context(),
			`UPDATE users
			 SET name = $1, email = $2, role = $3,
			     password_hash = COALESCE($4::text, password_hash),
			     token_version = token_version + CASE WHEN $4::text IS NULL THEN 0 ELSE 1 END,
			     updated_at = now()
			 WHERE id = $5
			 RETURNING `+userColumns,
			in.Name, in.Email, in.Role, newHash, id))
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "email sudah dipakai")
			return
		}
		if err != nil {
			serverError(w, err)
			return
		}

		if err := tx.Commit(r.Context()); err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, u)
	})

	// DELETE /users/{id}
	mux.HandleFunc("DELETE /users/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		tx, err := db.Begin(r.Context())
		if err != nil {
			serverError(w, err)
			return
		}
		defer tx.Rollback(r.Context())
		last, err := isLastAdmin(r.Context(), tx, id)
		if err != nil {
			serverError(w, err)
			return
		}
		if last {
			writeError(w, http.StatusConflict, lastAdminMessage)
			return
		}

		tag, err := tx.Exec(r.Context(), "DELETE FROM users WHERE id = $1", id)
		if err != nil {
			serverError(w, err)
			return
		}
		if tag.RowsAffected() == 0 {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			serverError(w, err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	})
}
