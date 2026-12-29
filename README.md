# Bookstore API

REST API sederhana untuk toko buku, dibuat sebagai bahan belajar Go untuk intern.

Berisi CRUD untuk tiga resource, ditambah pendaftaran dan login staf:

| Resource | Isi |
|---|---|
| `books` | katalog buku (judul, penulis, harga, stok) |
| `customers` | data pembeli |
| `users` | data staf toko (password disimpan sebagai hash) |

Stack: Go (hanya `net/http` bawaan), PostgreSQL, driver `pgx`.

## Urutan membaca kode

1. `main.go`: titik masuk program, konfigurasi, daftar route
2. `httpx.go`: helper JSON, error, id, dan pagination
3. `books.go`: contoh CRUD lengkap. **Pahami file ini dulu.**
4. `customers.go`: pola yang sama dengan books
5. `users.go`: pola yang sama, ditambah hash password dan email unik
6. `auth.go`: daftar, persetujuan, login, dan pengecekan token
7. `jwt.go`: isi dan tanda tangan token
8. `api_test.go` dan `auth_test.go`: cara menguji semua endpoint di atas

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

Opsional: isi data dummy (20 buku, 12 customer, 5 user dengan password `rahasia123`). Data hanya diisi bila tabel masih kosong.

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
| 401 | Belum login, atau email dan password tidak cocok |
| 403 | Sudah login tetapi tidak berhak, atau akun belum disetujui |
| 404 | Data tidak ditemukan |
| 409 | Konflik, misalnya email user sudah dipakai |
| 429 | Terlalu banyak percobaan login |
| 500 | Error di server |

## Contoh request

### Books

```sh
# Tambah buku
curl -X POST localhost:8080/books \
  -d '{"title":"Laskar Pelangi","author":"Andrea Hirata","price":85000,"stock":10}'

# Daftar buku
curl "localhost:8080/books?page=1&limit=10"

# Detail buku
curl localhost:8080/books/1

# Ubah buku (semua field dikirim ulang)
curl -X PUT localhost:8080/books/1 \
  -d '{"title":"Laskar Pelangi","author":"Andrea Hirata","price":90000,"stock":25}'

# Hapus buku
curl -i -X DELETE localhost:8080/books/1
```

### Customers

```sh
# Tambah customer (hanya name yang wajib)
curl -X POST localhost:8080/customers \
  -d '{"name":"Siti","email":"siti@mail.com","phone":"08123456789","address":"Bandung"}'

# Daftar customer
curl localhost:8080/customers

# Detail customer
curl localhost:8080/customers/1

# Ubah customer
curl -X PUT localhost:8080/customers/1 \
  -d '{"name":"Siti","email":"siti@mail.com","phone":"08123456789","address":"Jakarta"}'

# Hapus customer
curl -i -X DELETE localhost:8080/customers/1
```

### Akun staf

Staf mendaftar sendiri, admin menyetujui, lalu staf bisa login. Login membalas token JWT yang berlaku 8 jam. Kirim token itu di setiap request lewat header `Authorization: Bearer <token>`.

```sh
# Staf mendaftar. Role selalu staff, status pending.
curl -X POST localhost:8080/auth/register \
  -d '{"name":"Fitri","email":"fitri@toko.id","password":"rahasia123"}'

# Admin login, lalu simpan tokennya
curl -X POST localhost:8080/auth/login \
  -d '{"email":"andi@toko.id","password":"rahasia123"}'
TOKEN=<isi token dari balasan di atas>

# Melihat pendaftar, lalu menyetujui (6 = id pendaftar)
curl -H "Authorization: Bearer $TOKEN" "localhost:8080/users?status=pending"
curl -H "Authorization: Bearer $TOKEN" -X POST localhost:8080/users/6/approve

# Menolak pendaftar = menghapus user-nya
curl -i -H "Authorization: Bearer $TOKEN" -X DELETE localhost:8080/users/6

# Siapa pemilik token, lalu logout (berlaku untuk semua perangkat user itu)
curl -H "Authorization: Bearer $TOKEN" localhost:8080/auth/me
curl -i -H "Authorization: Bearer $TOKEN" -X POST localhost:8080/auth/logout
```

Request yang membawa token mengikuti role pemiliknya: `staff` hanya boleh membaca, `admin` boleh mengubah data.

> Request **tanpa** token belum ditolak oleh API, karena UI sekarang belum memakai token. Di VPS request itu dijaga basic auth di Caddy. Sebelum `/auth/register` dibuka untuk umum: pasang HTTPS, tolak request tanpa token, dan ganti password user dari `seed.sql`.

### Users

```sh
# Tambah user (role: admin atau staff, password minimal 8 karakter)
curl -X POST localhost:8080/users \
  -d '{"name":"Budi","email":"budi@toko.id","password":"rahasia123","role":"staff"}'

# Daftar user (password tidak pernah ditampilkan)
curl localhost:8080/users

# Detail user
curl localhost:8080/users/1

# Ubah user. Tanpa field password, password lama tetap berlaku.
curl -X PUT localhost:8080/users/1 \
  -d '{"name":"Budi Santoso","email":"budi@toko.id","role":"admin"}'

# Ganti password
curl -X PUT localhost:8080/users/1 \
  -d '{"name":"Budi Santoso","email":"budi@toko.id","role":"admin","password":"passwordbaru"}'

# Hapus user
curl -i -X DELETE localhost:8080/users/1
```

## Deploy ke VPS

Setup awal server: [docs/deploy.md](docs/deploy.md). Catatan alur sehari-hari: [NOTES.md](NOTES.md). Setelah setup, setiap update cukup:

```sh
./deploy/deploy.sh
```

## Rencana berikutnya

- Tahap 2, sebagian selesai: daftar, persetujuan, login JWT, dan hak akses per role untuk request bertoken. Sisanya: UI memakai token, lalu API menolak request tanpa token
- Tahap 3: pesanan (customer membeli buku, stok berkurang, memakai DB transaction)
