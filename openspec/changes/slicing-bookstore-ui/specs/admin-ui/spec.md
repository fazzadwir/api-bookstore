# Spec Delta

## Purpose

Web app admin "Bookstore Admin" untuk mengelola buku, customer, dan user toko lewat Bookstore API, sebagai demo UI yang seluruh datanya berasal dari API sungguhan.

## ADDED Requirements

### Requirement: Data hanya dari API
Semua data yang tampil di UI SHALL berasal dari response Bookstore API. UI MUST NOT berisi data contoh yang di-hardcode.

#### Scenario: Data mengikuti database
- **GIVEN** database berisi data dari `seed.sql`
- **WHEN** user membuka halaman Buku
- **THEN** tabel menampilkan buku yang sama dengan response `GET /books?page=1&limit=10`

### Requirement: Akses API same-origin
UI SHALL memanggil API dengan path relatif pada origin yang sama (`/books`, `/customers`, `/users`, `/health`), tanpa alamat server yang di-hardcode, sehingga API tidak membutuhkan CORS.

#### Scenario: Demo di VPS
- **GIVEN** UI disajikan di `http://<ip-vps>/app/` dan user sudah masuk lewat halaman login
- **WHEN** user membuka halaman Buku
- **THEN** request `GET /books` terkirim ke origin yang sama dengan header `Authorization` dan berhasil

#### Scenario: Dev lokal
- **GIVEN** API berjalan di `localhost:8080`
- **WHEN** developer menjalankan dev server UI
- **THEN** request API dari UI diteruskan ke `localhost:8080`

### Requirement: Navigasi halaman
UI SHALL memiliki sidebar dengan menu Buku, Customer, dan User. Menu halaman yang sedang dibuka MUST ditandai aktif, dan halaman MUST tetap sama setelah browser di-reload.

#### Scenario: Pindah halaman
- **WHEN** user mengklik menu "Customer"
- **THEN** halaman Customer tampil dan menu "Customer" ditandai aktif

#### Scenario: Reload
- **GIVEN** user sedang di halaman User
- **WHEN** user me-reload browser
- **THEN** halaman User tetap tampil

### Requirement: Indikator status server
Sidebar SHALL menampilkan "Server online" (titik hijau) bila `GET /health` merespons `200`, dan "Server offline" (titik merah) bila merespons selain `200` atau tidak bisa dihubungi. Status MUST dicek saat UI dibuka dan diperbarui secara berkala.

#### Scenario: Database mati
- **WHEN** `GET /health` merespons `503`
- **THEN** sidebar menampilkan titik merah dan teks "Server offline"

### Requirement: Daftar dengan pagination
Halaman Buku, Customer, dan User SHALL menampilkan data dari endpoint list dengan `page` dan `limit`, beserta teks "Halaman X dari Y · N data", pilihan jumlah per halaman, dan tombol "Sebelumnya"/"Berikutnya" yang nonaktif di halaman pertama/terakhir.

#### Scenario: Halaman pertama dari 20 buku
- **GIVEN** ada 20 buku
- **WHEN** user membuka halaman Buku dengan 10 per halaman
- **THEN** tampil 10 baris, teks "Halaman 1 dari 2 · 20 data", tombol "Sebelumnya" nonaktif

#### Scenario: Ganti jumlah per halaman
- **WHEN** user memilih "20 per halaman"
- **THEN** UI memanggil list dengan `limit=20&page=1`

### Requirement: Format tampilan data
UI SHALL menampilkan harga sebagai rupiah tanpa desimal ("Rp85.000"), badge merah "Habis" untuk stok 0, "-" abu-abu untuk field customer yang kosong, badge role "admin"/"staff", dan tanggal dibuat user dalam format Indonesia ("4 Des 2026"). Password MUST NOT tampil di mana pun.

#### Scenario: Stok habis
- **WHEN** buku memiliki `stock = 0`
- **THEN** kolom Stok menampilkan badge merah "Habis"

#### Scenario: Email customer kosong
- **WHEN** customer memiliki `email = ""`
- **THEN** kolom Email menampilkan "-" abu-abu

### Requirement: State loading, kosong, dan error
Area tabel SHALL menampilkan skeleton saat data dimuat, pesan kosong dengan tombol tambah bila `total = 0`, dan pesan "Gagal memuat data. Server tidak bisa dihubungi." dengan tombol "Coba lagi" bila request list gagal.

#### Scenario: Server mati saat memuat
- **WHEN** request `GET /books` gagal karena server tidak bisa dihubungi
- **THEN** area tabel menampilkan pesan error dan tombol "Coba lagi"

#### Scenario: Coba lagi
- **GIVEN** area tabel sedang menampilkan error
- **WHEN** server sudah hidup lalu user mengklik "Coba lagi"
- **THEN** data dimuat ulang dan tabel tampil

#### Scenario: Belum ada data
- **WHEN** `GET /customers` mengembalikan `meta.total = 0`
- **THEN** area tabel menampilkan pesan kosong dan tombol "+ Tambah Customer"

### Requirement: Tambah data
Tombol "+ Tambah" SHALL membuka modal form. Saat disimpan, UI MUST mengirim `POST` ke endpoint resource, lalu menutup modal, menampilkan toast sukses, dan memuat ulang daftar.

#### Scenario: Tambah buku berhasil
- **WHEN** user mengisi Judul, Penulis, Harga 85000, Stok 10 lalu klik "Simpan"
- **THEN** UI mengirim `POST /books` dengan `price` dan `stock` berupa angka, modal tertutup, toast "Buku berhasil ditambahkan" tampil, dan daftar dimuat ulang

### Requirement: Edit data
Tombol Edit SHALL membuka modal yang diisi dari `GET /{resource}/{id}`. Saat disimpan, UI MUST mengirim `PUT /{resource}/{id}` dengan semua field, lalu menampilkan toast sukses dan memuat ulang daftar.

#### Scenario: Edit customer
- **WHEN** user mengubah alamat customer lalu klik "Simpan Perubahan"
- **THEN** UI mengirim `PUT /customers/{id}` dengan semua field dan daftar menampilkan alamat baru

#### Scenario: Data sudah dihapus orang lain
- **WHEN** `GET` atau `PUT` untuk data yang diedit merespons `404`
- **THEN** modal tertutup, toast merah tampil, dan daftar dimuat ulang

### Requirement: Password user saat edit
Pada form Edit User, field Password SHALL kosong dan tidak wajib. Bila dibiarkan kosong, UI MUST NOT mengirim field `password` sehingga password lama tetap berlaku.

#### Scenario: Edit tanpa ganti password
- **WHEN** user mengubah role dan membiarkan Password kosong
- **THEN** body `PUT /users/{id}` tidak berisi field `password`

### Requirement: Hapus data
Tombol Hapus SHALL membuka dialog konfirmasi yang menyebut nama data. Setelah dikonfirmasi, UI MUST mengirim `DELETE /{resource}/{id}`, menampilkan toast sukses, dan memuat ulang daftar; bila halaman menjadi kosong dan bukan halaman pertama, UI pindah ke halaman sebelumnya.

#### Scenario: Batal hapus
- **WHEN** user mengklik "Batal" di dialog hapus
- **THEN** tidak ada request `DELETE` yang dikirim

#### Scenario: Hapus item terakhir di halaman 2
- **GIVEN** halaman 2 hanya berisi 1 buku
- **WHEN** user menghapus buku itu
- **THEN** UI menampilkan halaman 1

### Requirement: Validasi form di browser
Sebelum mengirim, form SHALL memeriksa aturan yang sama dengan API (field wajib, email berisi "@", harga dan stok bilangan bulat tidak negatif, password user 8–72 karakter saat dibuat) dan menampilkan pesan merah di bawah field yang salah tanpa mengirim request.

#### Scenario: Judul kosong
- **WHEN** user mengklik "Simpan" dengan Judul kosong
- **THEN** pesan "Judul wajib diisi" tampil di bawah field Judul dan tidak ada request terkirim

### Requirement: Error dari server
UI SHALL menampilkan pesan dari body `{"error": "..."}`: respons `400` di bawah field terkait bila field-nya dikenali, selain itu sebagai banner merah di form; respons `409` dari user sebagai banner "Email sudah dipakai"; error `5xx` atau jaringan sebagai toast merah. Modal MUST tetap terbuka dan isian tidak hilang.

#### Scenario: Email user sudah dipakai
- **WHEN** `POST /users` merespons `409` dengan `{"error": "email sudah dipakai"}`
- **THEN** banner merah "Email sudah dipakai" tampil di atas form dan isian tetap ada

#### Scenario: Server error saat simpan
- **WHEN** `PUT /books/1` merespons `500`
- **THEN** toast merah "Gagal menyimpan: internal server error" tampil dan modal tetap terbuka

### Requirement: Tampilan sesuai desain Stitch
UI SHALL mengikuti export Stitch "Bookstore Admin" (warna, font, radius, ikon, teks Bahasa Indonesia) dan hanya memakai tema gelap. UI MUST NOT memiliki latar putih atau terang di komponen mana pun.

#### Scenario: Modal dan toast
- **WHEN** modal, dialog, dropdown, atau toast tampil
- **THEN** latarnya memakai warna panel gelap dari desain, bukan putih

### Requirement: Keyboard dan aksesibilitas dasar
Modal dan dialog SHALL bisa ditutup dengan tombol Escape, memindahkan fokus ke field pertama saat dibuka, dan semua tombol ikon MUST memiliki label yang bisa dibaca screen reader.

#### Scenario: Tutup modal dengan Escape
- **WHEN** modal Tambah Buku terbuka dan user menekan Escape
- **THEN** modal tertutup tanpa mengirim request

### Requirement: Login
UI SHALL menampilkan halaman login sebelum halaman lain bila belum masuk. Kredensial dicek dengan memanggil endpoint API yang dikunci memakai akun basic auth yang sudah ada (`admin`, `dev`). Gagal login MUST tampil sebagai pesan di halaman login, bukan pop-up login bawaan browser.

#### Scenario: Password salah
- **WHEN** user mengisi username `admin` dengan password yang salah lalu klik "Masuk"
- **THEN** pesan "Username atau password salah" tampil dan tidak ada pop-up login browser

#### Scenario: Login berhasil
- **WHEN** user mengisi akun yang benar lalu klik "Masuk"
- **THEN** halaman Buku tampil dan nama user tampil di sidebar

### Requirement: Sesi login
UI SHALL menyimpan login sampai tab browser ditutup, mengirimkannya di setiap request API, dan menyediakan tombol "Keluar". Bila API merespons `401` di tengah sesi, UI MUST kembali ke halaman login dengan pesan "Sesi berakhir, silakan masuk lagi."

#### Scenario: Reload tetap masuk
- **GIVEN** user sudah masuk
- **WHEN** user me-reload browser
- **THEN** halaman tetap tampil tanpa login ulang

#### Scenario: Kredensial tidak berlaku lagi
- **GIVEN** user sudah masuk lalu password akunnya diganti di Caddy
- **WHEN** UI memanggil API
- **THEN** halaman login tampil dengan pesan "Sesi berakhir, silakan masuk lagi."
