# storefront

## ADDED Requirements

### Requirement: Katalog tanpa login
`GET /store/books` dan `GET /store/books/{id}` SHALL bisa dipanggil tanpa login, dan hanya membalas buku berstatus `published`. Data buku SHALL tidak memuat `stock`, `status`, `created_at`, dan `updated_at`. Ketersediaan ditampilkan sebagai `available`.

#### Scenario: Buku habis
- **WHEN** pembeli membuka buku yang stoknya 0
- **THEN** server merespons `200` dengan `available: false`

#### Scenario: Buku draft
- **WHEN** pembeli membuka buku berstatus `draft`
- **THEN** server merespons `404` yang sama persis dengan buku yang tidak ada

#### Scenario: Meminta draft lewat URL
- **WHEN** pembeli memanggil `GET /store/books?status=draft`
- **THEN** parameter itu diabaikan, dan hanya buku `published` yang dibalas

### Requirement: Mencari buku di toko
`GET /store/books` SHALL menerima `q`, `category` (slug), `in_stock`, dan `sort` (`newest`, `title`, `price_asc`, `price_desc`), dengan urutan awal `newest`. Kategori yang tidak dikenal SHALL membalas daftar kosong. Nilai `in_stock` atau `sort` yang tidak dikenal SHALL dibalas `400`.

### Requirement: Kategori di toko
`GET /store/categories` SHALL membalas kategori yang punya minimal satu buku `published`, urut nama, beserta `book_count`.

#### Scenario: Kategori hanya berisi draft
- **WHEN** semua buku di sebuah kategori berstatus `draft`
- **THEN** kategori itu tidak muncul

### Requirement: Hanya membaca
Metode selain `GET` dan `HEAD` di `/store/` SHALL dibalas `405`.
