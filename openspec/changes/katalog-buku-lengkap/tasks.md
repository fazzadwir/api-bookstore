# Tasks

## 1. Database

- [ ] 1.1 Tambah tabel `categories` dan kolom baru `books` di `schema.sql`; verifikasi aman dijalankan dua kali dan pada database yang sudah berisi data
- [ ] 1.2 Lengkapi `seed.sql`: 6 kategori, lalu kategori dan deskripsi untuk 20 buku; verifikasi `POST /reset` mengembalikannya

## 2. Kategori

- [ ] 2.1 Tulis `categories.go` dengan pola `books.go`; verifikasi test CRUD, 409 nama sama, dan 409 masih dipakai

## 3. Data dan pencarian buku

- [ ] 3.1 Perluas `Book`, `BookInput`, dan validasi; verifikasi `PUT` dari UI lama tidak mengosongkan field baru
- [ ] 3.2 Tambah `q`, `category_id`, `status`, dan `sort`; verifikasi `meta.total`, karakter `%`, dan nilai `sort` yang tidak dikenal

## 4. Cover

- [ ] 4.1 Tulis `covers.go`: upload, tampil, hapus; verifikasi bukan gambar 415, terlalu besar 413, staff 403, dan path keluar folder 404
- [ ] 4.2 Buat 20 cover contoh dan salin saat seed serta reset; verifikasi semua `cover_url` contoh membalas 200

## 5. Dokumentasi

- [ ] 5.1 Perbarui Swagger, `/docs`, README, dan `docs/deploy.md`; verifikasi semua respons cocok dengan spec OpenAPI

## 6. Pemasangan di server

- [ ] 6.1 Siapkan `StateDirectory`, `COVER_DIR`, aturan Caddy `/covers/`, dan backup folder cover dalam satu script dengan rollback
- [ ] 6.2 **(pemilik)** Jalankan script itu, lalu cek satu cover di browser

## 7. Desain

- [ ] 7.1 Tambah form buku lengkap, upload cover, dan kategori di Figma
