# Bookstore API

REST API sederhana untuk toko buku, dibuat sebagai bahan belajar Go untuk intern.

Berisi CRUD untuk empat resource, pendaftaran dan login staf, etalase dan akun untuk pembeli, serta pesanan:

| Resource | Isi |
|---|---|
| `books` | katalog buku: data lengkap, stok, dan cover |
| `categories` | kategori buku |
| `customers` | data pembeli, termasuk akun untuk login di toko |
| `users` | data staf toko (password disimpan sebagai hash) |
| `orders` | pesanan pembeli dan statusnya |

Stack: Go (hanya `net/http` bawaan), PostgreSQL, driver `pgx`.

## Urutan membaca kode

1. `main.go`: titik masuk program, konfigurasi, daftar route
2. `httpx.go`: helper JSON, error, id, dan pagination
3. `customers.go`: contoh CRUD lengkap yang paling sederhana. **Pahami file ini dulu.**
4. `categories.go`: pola yang sama, ditambah nama unik dan data yang masih dipakai
5. `books.go`: ditambah kategori, pencarian, dan transaksi. `isbn.go` memeriksa ISBN
6. `covers.go`: upload gambar
7. `store.go`: data yang boleh dilihat pembeli, tanpa login
8. `users.go`: hash password dan email unik
9. `auth.go`: daftar, login, dan pengecekan token
10. `jwt.go`: isi dan tanda tangan token
11. `store_auth.go`: akun pembeli. Polanya sama dengan `auth.go`, tetapi tokennya terpisah
12. `store_orders.go` dan `orders.go`: pesanan. Contoh transaksi yang aman saat banyak orang memesan bersamaan
13. `api_test.go`, `auth_test.go`, `catalog_test.go`, `store_test.go`, `store_auth_test.go`, dan `orders_test.go`: cara menguji semua endpoint di atas

## Setup di mesin baru

UI admin ada di repo terpisah, [slicing-bookstore](https://github.com/fazzadwir/slicing-bookstore). Clone keduanya berdampingan:

```sh
git clone https://github.com/fazzadwir/api-bookstore.git learn-api
git clone https://github.com/fazzadwir/slicing-bookstore.git
```

Untuk jalan di laptop tidak ada secret yang perlu disalin. Mesin yang juga dipakai untuk deploy butuh langkah tambahan: lihat [NOTES.md](NOTES.md), bagian "Mesin deploy baru".

## Menjalankan di laptop

Prasyarat: Go 1.27.4+ (sesuai `go.mod`) dan PostgreSQL.

macOS (Homebrew):

```sh
brew install go postgresql@17
brew services start postgresql@17
```

Ubuntu: `sudo apt install postgresql`. Paket `golang` dari apt biasanya terlalu lama, jadi pasang Go dari https://go.dev/dl/.

Buat database dan tabel:

```sh
createdb bookstore
psql bookstore -f schema.sql
```

Opsional: isi data dummy (20 buku, 12 customer, 5 user, 6 pesanan). Semua user dan akun pembeli `siti@mail.com` memakai password `rahasia123`. Data hanya diisi bila tabel masih kosong.

```sh
psql bookstore -f seed.sql
```

Jalankan server:

```sh
export DATABASE_URL=postgres://localhost:5432/bookstore
go run .
```

Server berjalan di `http://localhost:8080`. Cek dengan:

```sh
curl localhost:8080/health
# {"status":"ok"}
```

Environment variable yang dipakai:

| Nama | Wajib | Default | Contoh |
|---|---|---|---|
| `DATABASE_URL` | ya | - | `postgres://user:pass@localhost:5432/bookstore` |
| `ADDR` | tidak | `:8080` | `127.0.0.1:8080` |
| `ALLOW_RESET` | tidak | mati | `true` untuk mengaktifkan `POST /reset` dan tombol **Reset data** di `/docs` |
| `SEED_PASSWORD` | di VPS | password contoh dari `seed.sql` | password semua akun contoh, 12 sampai 72 karakter. Dipasang saat aplikasi mulai dan setiap reset |
| `COVER_DIR` | tidak | `covers` | `/var/lib/bookstore/covers`, folder gambar cover hasil upload |
| `JWT_SECRET` | di VPS | acak, berganti setiap restart | kunci tanda tangan token login, minimal 32 karakter: `openssl rand -hex 32` |
| `TEST_DATABASE_URL` | hanya untuk test DB | - | `postgres://localhost:5432/bookstore_test` (lihat bagian test) |

Tidak ada file `.env`: program membaca environment variable langsung. Di laptop cukup `export`; di VPS nilainya ada di `/etc/bookstore.env` (hanya bisa dibaca root, tidak ada di repo).

> `POST /reset` menghapus **semua** data lalu mengisi ulang dari `seed.sql`. Aktifkan hanya di database latihan.

## Dokumentasi API dan "Try it out"

Buka `http://localhost:8080/docs` (di VPS: `http://<ip>/docs`). Pilih endpoint di kiri, ubah URL atau body bila perlu, lalu klik **Kirim request**. Hasilnya tampil langsung, beserta perintah `curl` yang setara.

Halaman ini adalah satu file biasa, `docs/index.html`, tanpa library. Setiap kali menambah endpoint, tambahkan juga di daftar `endpoints` di file itu. `go test` akan gagal bila ada endpoint yang belum tercantum.

### Swagger

Buka `http://localhost:8080/swagger/` (di VPS: `http://<ip>/swagger/`) untuk dokumentasi dalam format OpenAPI: parameter, contoh isi, dan semua status error. Klik endpoint, lalu **Try it out** dan **Execute**.

Isinya ada di `docs/swagger/openapi.json`, yang juga bisa diimpor ke Postman. Setiap kali menambah atau mengubah endpoint, ubah juga file itu. `go test` akan gagal bila ada route yang belum tercantum, atau tercantum tetapi tidak ada. Warna halaman diatur di `docs/swagger/theme.css`. File lain di `docs/swagger/` adalah Swagger UI dan tidak perlu diubah.

## Menjalankan test

```sh
go test ./...            # hanya test yang tidak butuh database
```

Untuk menjalankan semua test, termasuk endpoint, siapkan database khusus test:

```sh
createdb bookstore_test
psql bookstore_test -f schema.sql
TEST_DATABASE_URL=postgres://localhost:5432/bookstore_test go test ./...
```

> Test mengosongkan semua tabel di `TEST_DATABASE_URL`. Jangan arahkan ke database yang berisi data penting.

Edge case ada di `edge_test.go` (semua endpoint), `edge_admin_test.go`, dan `edge_store_test.go`. Selain itu, setiap balasan yang diterima test dicocokkan dengan `openapi.json` (lihat `contract_test.go`), jadi status atau field yang belum tercatat di sana membuat test gagal.

## Aturan umum API

- Semua response berupa JSON.
- Error selalu berbentuk `{"error": "pesan"}`.
- List memakai `?page=` (default 1) dan `?limit=` (default 10, maksimum 100):
  ```json
  {"data": [...], "meta": {"page": 1, "limit": 10, "total": 15}}
  ```
- Harga (`price`) dalam rupiah, berupa bilangan bulat: `85000`, bukan `85000.00`.

| Status | Arti |
|---|---|
| 200 | OK |
| 201 | Data berhasil dibuat |
| 204 | Data berhasil dihapus (tanpa body) |
| 400 | Input salah (JSON rusak, field wajib kosong, id bukan angka) |
| 401 | Belum login, token tidak berlaku, atau email dan password tidak cocok |
| 403 | Sudah login tetapi tidak berhak |
| 404 | Data tidak ditemukan |
| 409 | Konflik, misalnya email sudah dipakai atau stok tidak cukup |
| 413 | File cover lebih dari 2 MB |
| 415 | File cover bukan JPEG atau PNG, atau gambarnya rusak |
| 429 | Terlalu banyak percobaan login atau pendaftaran |
| 500 | Error di server |

## Contoh request

Semua endpoint butuh login, kecuali `/health`, `/docs`, `/swagger/`, `/covers/`, buku dan kategori di `/store/`, daftar, dan login. Ambil token dulu, lalu buat singkatan `api` supaya token ikut di setiap request:

```sh
TOKEN=$(curl -s localhost:8080/auth/login -d '{"email":"andi@toko.id","password":"rahasia123"}' | jq -r .token)
api() { curl -H "Authorization: Bearer $TOKEN" "$@"; }
```

`andi@toko.id` adalah admin dari `seed.sql`. Role `staff` boleh menambah, mengubah, dan menghapus buku, kategori, customer, dan pesanan. Mengelola user dan reset khusus admin. Database tanpa `seed.sql` belum punya admin: daftar lewat `/auth/register`, lalu jadikan admin langsung di database:

```sh
psql bookstore -c "UPDATE users SET role = 'admin', status = 'active' WHERE email = 'email-kamu'"
```

### Etalase untuk pembeli

Terbuka tanpa login. Buku `draft` tidak muncul, dan jumlah stok hanya ditampilkan sebagai `available`.

```sh
# sort: newest (default), title, price_asc, price_desc
curl "localhost:8080/store/books?q=andrea&category=novel&in_stock=true&sort=price_asc"
curl localhost:8080/store/books/1
curl localhost:8080/store/categories
```

### Akun pembeli

Pembeli mendaftar sendiri dan langsung bisa login. Akunnya disimpan di tabel `customers`. Token pembeli hanya berlaku di `/store/`, dan token staf ditolak di sana.

```sh
# Daftar. Balasannya sudah berisi token. 409 bila email sudah ada di data customer.
curl -X POST localhost:8080/store/auth/register \
  -d '{"name":"Nina","email":"nina@mail.com","password":"rahasia123"}'

# Login, lalu buat singkatan seperti `api` di atas
PEMBELI=$(curl -s localhost:8080/store/auth/login -d '{"email":"siti@mail.com","password":"rahasia123"}' | jq -r .token)
toko() { curl -H "Authorization: Bearer $PEMBELI" "$@"; }

# Melihat profil, lalu mengubah nama, telepon, dan alamat
toko localhost:8080/store/me
toko -X PUT localhost:8080/store/me \
  -d '{"name":"Siti Nurhaliza","phone":"081234567801","address":"Jl. Dago No. 25, Bandung"}'

# Ganti password. Token lama hangus, dan balasannya berisi token baru.
toko -X PUT localhost:8080/store/me/password \
  -d '{"current_password":"rahasia123","new_password":"password-baru"}'

# Logout (berlaku untuk semua perangkat pembeli itu)
toko -i -X POST localhost:8080/store/auth/logout
```

Pembeli yang sudah dicatat staf tidak bisa mendaftar dengan email yang sama, karena belum ada verifikasi email. Staf bisa mengosongkan email di data lamanya bila pembeli itu ingin punya akun.

### Pesanan

Pembeli memesan, staf memproses. Pembayarannya disimulasikan: staf mengubah status menjadi `diproses` setelah uangnya diterima.

```
menunggu_pembayaran  ->  diproses  ->  dikirim  ->  selesai
          \________________/
                 dibatalkan (stok kembali)
```

```sh
# Pembeli memesan. Alamat diambil dari profil. total boleh dikirim, dan ditolak bila harganya sudah berubah.
toko -X POST localhost:8080/store/orders \
  -d '{"items":[{"book_id":1,"quantity":2},{"book_id":14,"quantity":1}],"total":268000}'

# Riwayat, detail, dan membatalkan sebelum dibayar
toko localhost:8080/store/orders
toko localhost:8080/store/orders/7
toko -X POST localhost:8080/store/orders/7/cancel

# Admin: daftar pesanan, lalu mengubah statusnya
api "localhost:8080/orders?status=menunggu_pembayaran&q=siti"
api -X PUT localhost:8080/orders/6/status -d '{"status":"diproses"}'
```

Buku dan customer yang punya pesanan tidak bisa dihapus (409). Buku cukup diubah menjadi `draft` supaya tidak tampil di toko.

### Books

```sh
# Tambah buku
api -X POST localhost:8080/books \
  -d '{"title":"Laskar Pelangi","author":"Andrea Hirata","price":85000,"stock":10}'

# Daftar buku
api "localhost:8080/books?page=1&limit=10"

# Cari, filter per kategori, dan urutkan
# sort: id, newest, title, price_asc, price_desc
api "localhost:8080/books?q=andrea&category_id=1&status=published&sort=price_asc"

# Detail buku
api localhost:8080/books/1

# Ubah buku. title, author, dan price selalu dikirim. stock hanya dikirim kalau memang diubah.
# Field lain yang tidak dikirim tidak berubah. Kirim null untuk mengosongkan.
api -X PUT localhost:8080/books/1 \
  -d '{"title":"Laskar Pelangi","author":"Andrea Hirata","price":90000,"category_id":1,"pages":529}'

# Pasang cover: JPEG atau PNG, maksimal 2 MB. Alamatnya ada di cover_url.
api -T cover.jpg localhost:8080/books/1/cover

# Lepas cover
api -i -X DELETE localhost:8080/books/1/cover

# Hapus buku
api -i -X DELETE localhost:8080/books/21
```

Field buku selain empat di atas: `isbn`, `publisher`, `published_year`, `pages`, `language`, `description`, `category_id`, dan `status` (`draft` atau `published`).

Cover di data contoh adalah gambar buatan sendiri dari folder `seed_covers/`, bukan cover asli dari penerbit.

### Categories

```sh
api localhost:8080/categories
api -X POST localhost:8080/categories -d '{"name":"Komik"}'
api -X PUT localhost:8080/categories/7 -d '{"name":"Komik & Manga"}'

# 409 bila masih ada buku di dalamnya
api -i -X DELETE localhost:8080/categories/7
```

### Customers

```sh
# Tambah customer (hanya name yang wajib)
api -X POST localhost:8080/customers \
  -d '{"name":"Siti","email":"siti@mail.com","phone":"08123456789","address":"Bandung"}'

# Daftar customer
api localhost:8080/customers

# Detail customer
api localhost:8080/customers/1

# Ubah customer
api -X PUT localhost:8080/customers/1 \
  -d '{"name":"Siti","email":"siti@mail.com","phone":"08123456789","address":"Jakarta"}'

# Hapus customer
api -i -X DELETE localhost:8080/customers/13
```

### Akun staf

Staf mendaftar sendiri, lalu langsung bisa login. Pendaftar selalu ber-role `staff`, jadi langsung bisa mengelola buku, kategori, customer, dan pesanan. Admin bisa menaikkan role-nya lewat `PUT /users/{id}`. Login membalas token JWT yang berlaku 8 jam. Kirim token itu di setiap request lewat header `Authorization: Bearer <token>`.

```sh
# Staf mendaftar. Role selalu staff.
curl -X POST localhost:8080/auth/register \
  -d '{"name":"Fitri","email":"fitri@toko.id","password":"rahasia123"}'

# Menghapus akun yang tidak dikenal (6 = id user)
api -i -X DELETE localhost:8080/users/6

# Siapa pemilik token, lalu logout (berlaku untuk semua perangkat user itu)
api localhost:8080/auth/me
api -i -X POST localhost:8080/auth/logout
```

> Sebelum data asli dimasukkan ke server: pasang HTTPS, supaya password dan token tidak terkirim apa adanya. Batasi juga pendaftaran staf, karena siapa pun yang mendaftar langsung bisa melihat data customer dan pesanan.

### Users

```sh
# Tambah user (role: admin atau staff, password minimal 8 karakter)
api -X POST localhost:8080/users \
  -d '{"name":"Budi","email":"budi@toko.id","password":"rahasia123","role":"staff"}'

# Daftar user (password tidak pernah ditampilkan)
api localhost:8080/users

# Detail user
api localhost:8080/users/1

# Ubah user. Tanpa field password, password lama tetap berlaku.
api -X PUT localhost:8080/users/1 \
  -d '{"name":"Budi Santoso","email":"budi@toko.id","role":"admin"}'

# Ganti password
api -X PUT localhost:8080/users/1 \
  -d '{"name":"Budi Santoso","email":"budi@toko.id","role":"admin","password":"passwordbaru"}'

# Hapus user
api -i -X DELETE localhost:8080/users/1
```

## Deploy ke VPS

Setup awal server: [docs/deploy.md](docs/deploy.md). Catatan alur sehari-hari: [NOTES.md](NOTES.md). Setelah setup, setiap update cukup:

```sh
./deploy/deploy.sh
```

## Rencana berikutnya

- UI admin (`slicing-bookstore`) memakai login token. Versi sekarang masih mengirim basic auth, jadi belum cocok dengan API ini
- HTTPS dan domain, verifikasi email, dan lupa password. Rinciannya di [docs/rencana-customer-side.md](docs/rencana-customer-side.md)
