# Rencana backend menuju customer side

Tujuan: backend siap dipakai toko online untuk pembeli, tanpa merusak back office yang sudah jalan. Semua pekerjaan ada di branch `customer-side`. `main` tidak disentuh sampai siap, karena push ke `main` langsung men-deploy.

## Urutan

| Tahap | Isi | Hasil yang terlihat |
|---|---|---|
| 1. Katalog lengkap (backend selesai) | data buku lengkap, kategori, cover, cari dan filter | buku tampil seperti di toko sungguhan |
| 2. Etalase publik (backend selesai) | endpoint baca buku tanpa login, khusus pembeli | halaman depan toko bisa dibuat |
| 3. Akun pembeli (backend selesai) | daftar, login, profil, alamat | pembeli punya akun sendiri |
| 4. Pesanan (backend selesai) | pesan buku, stok berkurang, status pesanan | alur belanja dari awal sampai selesai |

Tahap 1 dirinci di `openspec/changes/katalog-buku-lengkap/`, tahap 2 di `openspec/changes/etalase-publik/`. Akun server (basic auth) dihapus lewat `openspec/changes/login-wajib/`. Tahap 3 dirinci di `openspec/changes/akun-pembeli/`. Tahap 4 dirinci di `openspec/changes/pesanan/`.

## Tahap 1. Katalog lengkap

- Kolom buku baru: ISBN, penerbit, tahun terbit, jumlah halaman, bahasa, deskripsi, kategori, cover, dan status tampil.
- Tabel `categories` beserta CRUD-nya.
- Upload cover JPEG atau PNG, maksimal 2 MB. File disimpan di disk server, databasenya hanya menyimpan nama file.
- `GET /books` bisa dicari, difilter per kategori, dan diurutkan.
- 20 buku contoh mendapat kategori, deskripsi, dan cover buatan sendiri. Cover asli tidak dipakai, karena gambarnya milik penerbit dan repo ini public.

## Tahap 2. Etalase publik

- `GET /store/books`, `GET /store/books/{id}`, `GET /store/categories`, tanpa login dan hanya untuk membaca.
- Dipisah dari `/books` milik back office, supaya data internal tidak ikut terbuka. Pembeli hanya melihat tersedia atau habis, bukan jumlah stok.
- Buku berstatus draft tidak muncul.

## Tahap 3. Akun pembeli

- `POST /store/auth/register`, `POST /store/auth/login`, `POST /store/auth/logout`, `GET /store/me`, `PUT /store/me`, `PUT /store/me/password`.
- Akun disimpan di tabel `customers`, terpisah dari `users` milik staf. Token pembeli tidak bisa dipakai di endpoint back office, dan sebaliknya.
- Email pelanggan yang sudah dicatat staf tidak bisa langsung diambil alih lewat pendaftaran. Pendaftarannya dibalas 409.
- Belum ada: verifikasi email, lupa password, dan mengubah email sendiri. Ketiganya butuh layanan pengirim email.

## Tahap 4. Pesanan

- Pembeli: `POST /store/orders`, `GET /store/orders`, `GET /store/orders/{id}`, `POST /store/orders/{id}/cancel`. Back office: `GET /orders`, `GET /orders/{id}`, `PUT /orders/{id}/status`.
- Keranjang disimpan di browser. Server hanya menerima isinya saat memesan, dan harga selalu diambil dari database.
- Tabel `orders` dan `order_items`. Harga dan judul disalin saat memesan, jadi perubahan harga tidak mengubah pesanan lama.
- Stok dikurangi dalam satu transaksi, supaya dua pembeli tidak bisa membeli stok terakhir yang sama.
- Status: `menunggu_pembayaran`, `diproses`, `dikirim`, `selesai`, `dibatalkan`. Batal mengembalikan stok.
- Pembayaran disimulasikan: admin menandai lunas. Payment gateway di luar cakupan.
- Buku yang pernah dipesan tidak bisa dihapus, hanya disembunyikan.
- Satu pembeli paling banyak punya 5 pesanan yang belum dibayar, supaya stok tidak bisa ditahan tanpa batas.
- Belum ada: ongkos kirim, nomor resi, dan pembatalan otomatis bila tidak dibayar.

## Syarat sebelum pembeli boleh masuk

- HTTPS dan domain di server, karena password dan alamat pembeli dikirim lewat jaringan.
- UI admin memakai token login. API sudah menolak request back office tanpa token, jadi UI yang lama tidak bisa dipakai dengan versi ini.
- `SEED_PASSWORD` diisi di server, supaya password contoh di repo tidak berlaku di sana.
