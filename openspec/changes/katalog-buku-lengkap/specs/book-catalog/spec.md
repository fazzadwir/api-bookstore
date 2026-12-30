# book-catalog

## MODIFIED Requirements

### Requirement: Representasi buku
Buku SHALL direpresentasikan dengan field lama (`id`, `title`, `author`, `price`, `stock`, `created_at`, `updated_at`) ditambah `isbn`, `publisher`, `published_year`, `pages`, `language`, `description`, `category` (`{"id", "name", "slug"}` atau `null`), `status`, dan `cover_url`.

#### Scenario: Buku lama
- **WHEN** client mengambil buku yang dibuat sebelum perubahan ini
- **THEN** field lama tidak berubah, `status` bernilai `published`, dan field baru kosong atau `null`

### Requirement: Mengubah buku
`PUT /books/{id}` SHALL tetap mewajibkan `title`, `author`, `price`, dan `stock`. Field baru yang tidak dikirim SHALL dibiarkan seperti semula.

#### Scenario: Edit dari UI lama
- **WHEN** client mengirim `PUT /books/1` hanya dengan empat field lama
- **THEN** server merespons `200`, dan deskripsi serta kategori buku tetap ada

### Requirement: Melihat buku
`GET /books` SHALL menerima `q`, `category_id`, `status`, dan `sort` selain `page` dan `limit`. `meta.total` SHALL menghitung hasil setelah difilter. Nilai `sort` atau `status` yang tidak dikenal SHALL dibalas `400`.

#### Scenario: Cari dan filter
- **WHEN** client memanggil `GET /books?q=andrea&sort=price_asc`
- **THEN** server merespons buku yang judul, penulis, atau ISBN-nya memuat "andrea", dari harga termurah

## ADDED Requirements

### Requirement: Validasi data lengkap
Sistem SHALL merespons `400` bila ISBN bukan 10 atau 13 digit yang valid, tahun terbit di luar 1000 sampai tahun depan, jumlah halaman kurang dari 1, deskripsi lebih dari 5000 karakter, atau kategori tidak ada. ISBN yang sudah dipakai buku lain SHALL dibalas `409`.
