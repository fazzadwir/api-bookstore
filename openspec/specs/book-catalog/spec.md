# book-catalog Specification

## Purpose

Mengelola katalog buku yang dijual toko: judul, penulis, harga, dan stok. Tahap 3 nanti memakai stok ini saat customer membeli buku.

## Requirements

### Requirement: Representasi buku
Buku SHALL direpresentasikan sebagai `{"id", "title", "author", "price", "stock", "created_at", "updated_at"}`. `price` berupa bilangan bulat dalam rupiah (tanpa desimal), `stock` berupa bilangan bulat.

#### Scenario: Harga bilangan bulat
- **WHEN** client mengambil data buku dengan harga Rp85.000
- **THEN** field `price` bernilai `85000`

### Requirement: Membuat buku
`POST /books` SHALL membuat buku dari `title`, `author`, `price`, dan `stock`, lalu merespons `201` dengan data buku baru.

#### Scenario: Create berhasil
- **WHEN** client mengirim `POST /books` dengan `{"title": "Laskar Pelangi", "author": "Andrea Hirata", "price": 85000, "stock": 10}`
- **THEN** server merespons `201` dengan data buku berisi `id` baru

### Requirement: Validasi data buku
Sistem SHALL merespons `400` bila `title` kosong, `author` kosong, `price` negatif, atau `stock` negatif.

#### Scenario: Harga negatif
- **WHEN** client mengirim `POST /books` dengan `price = -1`
- **THEN** server merespons `400`

#### Scenario: Stok nol diperbolehkan
- **WHEN** client mengirim `POST /books` dengan `stock = 0` dan field lain valid
- **THEN** server merespons `201`

### Requirement: Melihat buku
`GET /books` SHALL mengembalikan daftar buku dengan pagination sesuai `api-conventions`, dan `GET /books/{id}` SHALL mengembalikan satu buku atau `404` bila tidak ada.

#### Scenario: Detail buku
- **WHEN** client memanggil `GET /books/1` dan buku 1 ada
- **THEN** server merespons `200` dengan data buku tersebut

### Requirement: Mengubah buku
`PUT /books/{id}` SHALL mengganti seluruh field yang bisa diubah (`title`, `author`, `price`, `stock`) dengan aturan validasi yang sama seperti create, memperbarui `updated_at`, lalu merespons `200`, atau `404` bila buku tidak ada.

#### Scenario: Update stok
- **WHEN** client mengirim `PUT /books/1` dengan `stock = 25` dan field lain valid
- **THEN** server merespons `200` dan `GET /books/1` mengembalikan `stock = 25`

### Requirement: Menghapus buku
`DELETE /books/{id}` SHALL menghapus buku secara permanen dan merespons `204` tanpa body, atau `404` bila buku tidak ada.

#### Scenario: Delete buku yang tidak ada
- **WHEN** client memanggil `DELETE /books/99999`
- **THEN** server merespons `404`
