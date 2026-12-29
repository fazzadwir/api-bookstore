package main

// Pesanan. File ini berisi data pesanan dan endpoint back office. Endpoint pembeli, termasuk
// membuat pesanan, ada di store_orders.go.
//
// Pembayaran disimulasikan: admin menandai pesanan "diproses" setelah uangnya diterima.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	orderUnpaid    = "menunggu_pembayaran"
	orderPaid      = "diproses"
	orderShipped   = "dikirim"
	orderDone      = "selesai"
	orderCancelled = "dibatalkan"
)

var orderStatuses = []string{orderUnpaid, orderPaid, orderShipped, orderDone, orderCancelled}

// orderNext berisi status berikutnya yang boleh dipilih admin. Yang tidak tercantum ditolak,
// misalnya membatalkan pesanan yang sudah dikirim. Selesai dan dibatalkan adalah status akhir.
var orderNext = map[string][]string{
	orderUnpaid:  {orderPaid, orderCancelled},
	orderPaid:    {orderShipped, orderCancelled},
	orderShipped: {orderDone},
}

// Order dipakai back office dan pembeli. Customer hanya diisi untuk back office.
type Order struct {
	ID        int64          `json:"id"`
	Status    string         `json:"status"`
	Items     []OrderItem    `json:"items"`
	Total     int64          `json:"total"`
	Name      string         `json:"name"` // penerima, telepon, dan alamat pengiriman
	Phone     string         `json:"phone"`
	Address   string         `json:"address"`
	Customer  *OrderCustomer `json:"customer,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// OrderItem menyimpan judul, penulis, dan harga saat memesan. Hanya cover yang selalu terbaru.
type OrderItem struct {
	BookID   int64   `json:"book_id"`
	Title    string  `json:"title"`
	Author   string  `json:"author"`
	Price    int64   `json:"price"`
	Quantity int     `json:"quantity"`
	CoverURL *string `json:"cover_url"`
}

// OrderCustomer adalah akun yang memesan.
type OrderCustomer struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// orderFilter memilih pesanan yang diambil. Nilai kosong berarti tidak disaring.
type orderFilter struct {
	id         int64
	customerID int64
	status     string
	pattern    string // untuk ILIKE: penerima, atau nama dan email pembeli
}

// listOrders mengambil satu halaman pesanan dari yang terbaru, dan mengisi page.Total.
func listOrders(ctx context.Context, db *pgxpool.Pool, f orderFilter, page *Page) ([]Order, error) {
	const from = ` FROM orders o JOIN customers c ON c.id = o.customer_id
		WHERE ($1::bigint = 0 OR o.id = $1)
		AND ($2::bigint = 0 OR o.customer_id = $2)
		AND ($3::text = '' OR o.status = $3)
		AND ($4::text = '' OR o.name ILIKE $4 OR c.name ILIKE $4 OR c.email ILIKE $4)`
	args := []any{f.id, f.customerID, f.status, f.pattern}

	if err := db.QueryRow(ctx, "SELECT COUNT(*)"+from, args...).Scan(&page.Total); err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx,
		`SELECT o.id, o.status, o.total, o.name, o.phone, o.address, o.created_at, o.updated_at,
			c.id, c.name, c.email`+from+` ORDER BY o.created_at DESC, o.id DESC LIMIT $5 OFFSET $6`,
		append(args, page.Limit, page.Offset())...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	orders := []Order{}
	index := map[int64]int{} // id pesanan -> posisinya di orders
	ids := []int64{}
	for rows.Next() {
		o := Order{Items: []OrderItem{}, Customer: &OrderCustomer{}}
		err := rows.Scan(&o.ID, &o.Status, &o.Total, &o.Name, &o.Phone, &o.Address, &o.CreatedAt, &o.UpdatedAt,
			&o.Customer.ID, &o.Customer.Name, &o.Customer.Email)
		if err != nil {
			return nil, err
		}
		index[o.ID] = len(orders)
		ids = append(ids, o.ID)
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Isi semua pesanan diambil dalam satu query, bukan satu query per pesanan.
	items, err := db.Query(ctx,
		`SELECT i.order_id, i.book_id, i.title, i.author, i.price, i.quantity, b.cover
		 FROM order_items i JOIN books b ON b.id = i.book_id
		 WHERE i.order_id = ANY($1) ORDER BY i.order_id, i.book_id`, ids)
	if err != nil {
		return nil, err
	}
	defer items.Close()
	for items.Next() {
		var orderID int64
		var i OrderItem
		var cover string
		if err := items.Scan(&orderID, &i.BookID, &i.Title, &i.Author, &i.Price, &i.Quantity, &cover); err != nil {
			return nil, err
		}
		if cover != "" {
			url := "/covers/" + cover
			i.CoverURL = &url
		}
		o := &orders[index[orderID]]
		o.Items = append(o.Items, i)
	}
	return orders, items.Err()
}

// getOrder mengambil satu pesanan. customerID 0 berarti milik siapa pun.
func getOrder(ctx context.Context, db *pgxpool.Pool, id, customerID int64) (Order, error) {
	orders, err := listOrders(ctx, db, orderFilter{id: id, customerID: customerID}, &Page{Page: 1, Limit: 1})
	if err != nil {
		return Order{}, err
	}
	if len(orders) == 0 {
		return Order{}, pgx.ErrNoRows
	}
	return orders[0], nil
}

// orderConflict adalah penolakan karena keadaan data, dan dibalas 409 dengan pesannya.
type orderConflict string

func (e orderConflict) Error() string { return string(e) }

func writeOrderError(w http.ResponseWriter, err error) {
	var conflict orderConflict
	switch {
	case errors.As(err, &conflict):
		writeError(w, http.StatusConflict, conflict.Error())
	case errors.Is(err, pgx.ErrNoRows):
		writeError(w, http.StatusNotFound, "order not found")
	default:
		serverError(w, err)
	}
}

// changeOrderStatus mengubah status dalam satu transaksi. Pembatalan mengembalikan stok.
// allowed menentukan boleh atau tidaknya, dari status yang sekarang.
func changeOrderStatus(ctx context.Context, db *pgxpool.Pool, id, customerID int64, to string,
	allowed func(from string) error) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// FOR UPDATE: dua pembatalan bersamaan tidak boleh mengembalikan stok dua kali.
	var from string
	err = tx.QueryRow(ctx,
		"SELECT status FROM orders WHERE id = $1 AND ($2::bigint = 0 OR customer_id = $2) FOR UPDATE",
		id, customerID).Scan(&from)
	if err != nil {
		return err
	}
	if err := allowed(from); err != nil {
		return err
	}

	if to == orderCancelled {
		// Buku dikunci urut id, sama seperti saat memesan. Tanpa urutan yang sama, dua transaksi
		// bisa saling menunggu selamanya (deadlock).
		_, err := tx.Exec(ctx,
			`SELECT 1 FROM books WHERE id IN (SELECT book_id FROM order_items WHERE order_id = $1)
			 ORDER BY id FOR UPDATE`, id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx,
			`UPDATE books b SET stock = b.stock + i.quantity
			 FROM order_items i WHERE i.order_id = $1 AND i.book_id = b.id`, id)
		if err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, "UPDATE orders SET status = $1, updated_at = now() WHERE id = $2", to, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type OrderStatusInput struct {
	Status string `json:"status"`
}

const orderStatusHelp = "status harus menunggu_pembayaran, diproses, dikirim, selesai, atau dibatalkan"

func registerOrderRoutes(mux *http.ServeMux, db *pgxpool.Pool) {
	// GET /orders?page=1&limit=10&q=siti&status=diproses
	mux.HandleFunc("GET /orders", func(w http.ResponseWriter, r *http.Request) {
		page, err := parsePage(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		f := orderFilter{pattern: searchPattern(r.URL.Query().Get("q")), status: r.URL.Query().Get("status")}
		if f.status != "" && !slices.Contains(orderStatuses, f.status) {
			writeError(w, http.StatusBadRequest, orderStatusHelp)
			return
		}
		orders, err := listOrders(r.Context(), db, f, &page)
		if err != nil {
			serverError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, List[Order]{Data: orders, Meta: page})
	})

	// GET /orders/{id}
	mux.HandleFunc("GET /orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		o, err := getOrder(r.Context(), db, id, 0)
		if err != nil {
			writeOrderError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, o)
	})

	// PUT /orders/{id}/status
	mux.HandleFunc("PUT /orders/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		id, err := parseID(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		var in OrderStatusInput
		if err := decodeJSON(w, r, &in); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		to := strings.TrimSpace(in.Status)
		if !slices.Contains(orderStatuses, to) {
			writeError(w, http.StatusBadRequest, orderStatusHelp)
			return
		}

		err = changeOrderStatus(r.Context(), db, id, 0, to, func(from string) error {
			if !slices.Contains(orderNext[from], to) {
				return orderConflict("status " + from + " tidak bisa diubah menjadi " + to)
			}
			return nil
		})
		if err != nil {
			writeOrderError(w, err)
			return
		}
		o, err := getOrder(r.Context(), db, id, 0)
		if err != nil {
			writeOrderError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, o)
	})
}
