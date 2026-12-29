# Proposal

## Why

Buku sekarang hanya punya judul, penulis, harga, dan stok. Itu cukup untuk latihan CRUD, tetapi tidak cukup untuk toko yang dilihat pembeli: tidak ada cover, kategori, deskripsi, atau pencarian. Data ini dilengkapi dulu di back office, karena customer side nanti hanya menampilkannya.

Rencana besarnya ada di `docs/rencana-customer-side.md`. Change ini adalah tahap 1.

## What Changes

- **Data buku**: tambah `isbn`, `publisher`, `published_year`, `pages`, `language`, `description`, `category_id`, `status` (`draft` atau `published`), dan `cover_url`.
- **Kategori**: tabel dan CRUD `/categories`.
- **Cover**: `PUT /books/{id}/cover`, `DELETE /books/{id}/cover`, dan `GET /covers/{file}`.
- **Pencarian**: `GET /books` menerima `q`, `category_id`, `status`, dan `sort`.
- **Data contoh**: kategori, deskripsi, dan cover untuk 20 buku.
- **Dokumentasi**: Swagger, `/docs`, dan README mengikuti.

## Capabilities

### New Capabilities

- `book-category`: mengelola kategori buku.
- `book-cover`: mengunggah, menampilkan, dan menghapus gambar cover.

### Modified Capabilities

- `book-catalog`: data buku lebih lengkap, dan daftar buku bisa dicari, difilter, serta diurutkan.

## Impact

- Kode: `books.go`, file baru `categories.go` dan `covers.go`, `schema.sql`, `seed.sql`, `reset.go`, Swagger, dan test.
- Server: folder data `/var/lib/bookstore/covers` lewat `StateDirectory` di systemd, env `COVER_DIR`, aturan Caddy untuk `/covers/`, dan backup folder cover.
- UI admin yang ada tetap jalan. Form buku baru bisa menyusul.
- Di luar cakupan: endpoint untuk pembeli, akun pembeli, pesanan, beberapa gambar per buku, dan ubah ukuran gambar otomatis.
