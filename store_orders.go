package main

// Pesanan dari sisi pembeli. Semua endpoint di sini memakai token pembeli, dan pembeli hanya bisa
// melihat pesanannya sendiri.
//
// Keranjang tidak disimpan di server. UI menyimpannya di browser, lalu mengirim semuanya sekaligus.

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxOrderItems    = 50
	maxOrderQuantity = 99

	// Stok berkurang sejak memesan. Tanpa batas ini, satu akun bisa menahan semua stok tanpa membayar.
	maxUnpaidOrders = 5
)

type OrderItemInput struct {
	BookID   int64 `json:"book_id"`
	Quantity int   `json:"quantity"`
}

// OrderInput adalah isi keranjang dan tujuan pengirimannya. Harga tidak pernah diambil dari client.
type OrderInput struct {
	Items []OrderItemInput `json:"items"`

	// Total yang dilihat pembeli di keranjang. Opsional. Bila harganya sudah berubah, pesanan
	// ditolak supaya pembeli tidak membayar lebih dari yang ia setujui.
	Total *int64 `json:"total"`

	ProfileInput // tujuan pengiriman. Yang kosong diisi dari profil
}

func (in *OrderInput) validate(a Account) error {
	if len(in.Items) == 0 {
		return errors.New("items wajib diisi")
	}
	if len(in.Items) > maxOrderItems {
		return errors.New("items maksimal 50 buku")
	}
	seen := map[int64]bool{}
	for _, i := range in.Items {
		switch {
		case i.BookID < 1:
			return errors.New("book_id harus bilangan bulat positif")
		case i.Quantity < 1 || i.Quantity > maxOrderQuantity:
			return errors.New("quantity harus 1 sampai 99")
		case seen[i.BookID]:
			return errors.New("book_id tidak boleh kembar, gabungkan quantity-nya")
		}
		seen[i.BookID] = true
	}

	in.trim() // isian yang hanya berisi spasi dianggap kosong
	in.Name = cmp.Or(in.Name, a.Name)
	in.Phone = cmp.Or(in.Phone, a.Phone)
	in.Address = cmp.Or(in.Address, a.Address)
	if err := in.ProfileInput.validate(); err != nil {
		return err
	}
	switch {
	case in.Phone == "":
		return errors.New("phone wajib diisi untuk pengiriman")
	case in.Address == "":
		return errors.New("address wajib diisi untuk pengiriman")
	}
	return nil
}

// createOrder mengurangi stok dan menyimpan pesanan dalam satu transaksi. Bila satu buku saja
// stoknya kurang, semuanya dibatalkan.
func createOrder(ctx context.Context, db *pgxpool.Pool, customerID int64, in OrderInput) (int64, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Baris pembeli dikunci, supaya dua pesanan bersamaan tidak melewati batas di bawah.
	if _, err := tx.Exec(ctx, "SELECT 1 FROM customers WHERE id = $1 FOR UPDATE", customerID); err != nil {
		return 0, err
	}
	var unpaid int
	err = tx.QueryRow(ctx, "SELECT COUNT(*) FROM orders WHERE customer_id = $1 AND status = $2",
		customerID, orderUnpaid).Scan(&unpaid)
	if err != nil {
		return 0, err
	}
	if unpaid >= maxUnpaidOrders {
		return 0, orderConflict("masih ada 5 pesanan yang belum dibayar")
	}

	// Urut id, supaya semua transaksi mengunci buku dengan urutan yang sama (lihat orders.go).
	items := slices.SortedFunc(slices.Values(in.Items), func(a, b OrderItemInput) int {
		return cmp.Compare(a.BookID, b.BookID)
	})
	books := make([]Book, len(items))
	var total int64
	for n, i := range items {
		b := &books[n]
		// Syarat stock >= $2 diperiksa sambil mengunci barisnya, jadi stok tidak pernah minus
		// walaupun dua pembeli memesan buku terakhir bersamaan.
		err := tx.QueryRow(ctx,
			`UPDATE books SET stock = stock - $2 WHERE id = $1 AND status = 'published' AND stock >= $2
			 RETURNING title, author, price`, i.BookID, i.Quantity).Scan(&b.Title, &b.Author, &b.Price)
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, unavailable(ctx, tx, i.BookID)
		}
		if err != nil {
			return 0, err
		}
		if b.Price > maxPrice { // data dari sebelum harga dibatasi
			return 0, orderConflict("harga " + b.Title + " sedang diperiksa toko")
		}
		total += b.Price * int64(i.Quantity)
	}
	if in.Total != nil && *in.Total != total {
		return 0, orderConflict("harga berubah, periksa lagi keranjangnya")
	}

	var id int64
	err = tx.QueryRow(ctx,
		`INSERT INTO orders (customer_id, total, name, phone, address)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		customerID, total, in.Name, in.Phone, in.Address).Scan(&id)
	if err != nil {
		return 0, err
	}
	for n, i := range items {
		_, err := tx.Exec(ctx,
			`INSERT INTO order_items (order_id, book_id, title, author, price, quantity)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			id, i.BookID, books[n].Title, books[n].Author, books[n].Price, i.Quantity)
		if err != nil {
			return 0, err
		}
	}
	return id, tx.Commit(ctx)
}

// unavailable menjelaskan kenapa buku tidak bisa dipesan. Jumlah stoknya tidak disebut, sama seperti
// di etalase. Buku draft dibalas sama dengan buku yang tidak ada.
func unavailable(ctx context.Context, tx pgx.Tx, bookID int64) error {
	var title string
	err := tx.QueryRow(ctx, "SELECT title FROM books WHERE id = $1 AND status = 'published'", bookID).Scan(&title)
	if errors.Is(err, pgx.ErrNoRows) {
		return orderConflict(fmt.Sprintf("buku dengan id %d sudah tidak dijual", bookID))
	}
	if err != nil {
		return err
	}
	return orderConflict("stok " + title + " tidak cukup")
}

func registerStoreOrderRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// respond mengirim satu pesanan milik pembeli yang login.
	respond := func(w http.ResponseWriter, r *http.Request, status int, id int64) {
		o, err := getOrder(r.Context(), db, id, currentAccount(r).ID)
		if err != nil {
			writeOrderError(w, err)
			return
		}
		o.Customer = nil
		writeJSON(w, status, o)
	}

	// POST /store/orders
	mux.HandleFunc("POST /store/orders", func(w http.ResponseWriter, r *http.Request) {
		var in OrderInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		a := currentAccount(r)
		if err := in.validate(a); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		id, err := createOrder(r.Context(), db, a.ID, in)
		if err != nil {
			writeOrderError(w, err)
			return
		}
		respond(w, r, http.StatusCreated, id)
	})

	// GET /store/orders?page=1&limit=10
	mux.HandleFunc("GET /store/orders", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		orders, err := listOrders(r.Context(), db, orderFilter{customerID: currentAccount(r).ID}, &page)
		if err != nil {
			serverError(w, err)
			return
		}
		for i := range orders {
			orders[i].Customer = nil
		}
		writeJSON(w, http.StatusOK, List[Order]{Data: orders, Meta: page})
	})

	// GET /store/orders/{id}. Pesanan orang lain dibalas sama dengan pesanan yang tidak ada.
	mux.HandleFunc("GET /store/orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		respond(w, r, http.StatusOK, id)
	})

	// POST /store/orders/{id}/cancel. Setelah dibayar, pembatalan lewat toko.
	mux.HandleFunc("POST /store/orders/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		err = changeOrderStatus(r.Context(), db, id, currentAccount(r).ID, orderCancelled, func(from string) error {
			if from != orderUnpaid {
				return orderConflict("pesanan ini tidak bisa dibatalkan lagi")
			}
			return nil
		})
		if err != nil {
			writeOrderError(w, err)
			return
		}
		respond(w, r, http.StatusOK, id)
	})
}
