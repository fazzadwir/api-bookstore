# Prompt Google Stitch: Admin Toko Buku

Semua layar **dark mode**. Bila Stitch punya pilihan tema, set ke **Dark** sebelum generate.

Cara pakai: tempel **Prompt 1** untuk membuat layar pertama sekaligus gaya visualnya. Setelah itu tempel Prompt 2 dan seterusnya satu per satu di project yang sama, supaya semua layar memakai gaya yang konsisten.

Setiap field, data contoh, dan aturan di bawah sudah disesuaikan dengan Bookstore API, jadi desainnya nanti bisa langsung dihubungkan ke endpoint yang ada.

---

## Prompt 1: Gaya visual + Daftar Buku

```
Desain web app admin untuk toko buku bernama "Bookstore Admin". Desktop, gaya modern dan bersih seperti dashboard developer (mirip GitHub dark / Linear). Semua teks UI dalam Bahasa Indonesia.

WAJIB DARK MODE: seluruh aplikasi hanya memakai tema gelap. Jangan buat versi light mode, jangan pakai latar putih atau abu-abu terang di bagian mana pun (sidebar, tabel, modal, form, dropdown, toast). Teks utama terang (#e6edf3), teks sekunder abu-abu (#9198a1).

Gaya:
- Latar sangat gelap (#0d1117), panel sedikit lebih terang (#161b22), garis tipis abu-abu (#30363d).
- Aksen hijau untuk aksi utama, merah untuk aksi hapus dan badge "Habis".
- Font sans-serif yang bersih, angka rapi rata kanan di tabel.
- Sudut membulat kecil (6-8px), tanpa bayangan berlebihan.

Layout:
- Sidebar kiri tetap: logo teks "Bookstore Admin", menu "Buku" (aktif), "Customer", "User". Di bagian bawah sidebar ada indikator status server: titik hijau + "Server online".
- Area utama: judul halaman "Buku", subjudul "Kelola katalog buku toko", tombol hijau "+ Tambah Buku" di kanan atas.

Tabel buku dengan kolom: ID, Judul, Penulis, Harga, Stok, Aksi.
- Harga dalam format rupiah tanpa desimal, contoh "Rp85.000".
- Stok berupa angka. Bila stok 0, tampilkan badge merah "Habis".
- Kolom Aksi berisi ikon Edit (pensil) dan Hapus (tempat sampah merah).

Isi 10 baris data contoh:
1 | Laskar Pelangi | Andrea Hirata | Rp85.000 | 24
2 | Sang Pemimpi | Andrea Hirata | Rp79.000 | 15
3 | Edensor | Andrea Hirata | Rp79.000 | 9
4 | Bumi Manusia | Pramoedya Ananta Toer | Rp132.000 | 12
5 | Anak Semua Bangsa | Pramoedya Ananta Toer | Rp125.000 | 7
6 | Cantik Itu Luka | Eka Kurniawan | Rp125.000 | 6
7 | Lelaki Harimau | Eka Kurniawan | Rp98.000 | 0 (Habis)
8 | Ronggeng Dukuh Paruk | Ahmad Tohari | Rp89.000 | 11
9 | Negeri 5 Menara | Ahmad Fuadi | Rp95.000 | 18
10 | Perahu Kertas | Dee Lestari | Rp105.000 | 14

Di bawah tabel ada pagination: teks "Halaman 1 dari 2 · 20 data" di kiri, di kanan dropdown "10 per halaman" dan tombol "Sebelumnya" (nonaktif) dan "Berikutnya".
```

---

## Prompt lanjutan sekaligus (setelah Prompt 1 jadi)

Tempel di project yang sama setelah layar Daftar Buku jadi. Kalau Stitch hanya membuat sebagian layar, lanjutkan dengan Prompt 2–9 di bawah untuk layar yang belum ada.

```
Lanjutkan desain "Bookstore Admin" ini. Buat SEMUA layar berikut sebagai screen terpisah, memakai gaya, warna, sidebar, dan komponen yang persis sama dengan layar Daftar Buku yang sudah ada. Semua layar WAJIB dark mode (latar #0d1117, panel #161b22, garis #30363d), tanpa latar putih. Semua teks dalam Bahasa Indonesia.

1. Modal "Tambah Buku" di atas Daftar Buku yang diredupkan. Field: Judul*, Penulis*, Harga (Rp)* (angka bulat, prefix "Rp"), Stok* (angka, min 0). Contoh error merah di bawah Judul: "Judul wajib diisi". Tombol "Batal" dan "Simpan" (hijau).

2. Modal "Edit Buku": field terisi Laskar Pelangi / Andrea Hirata / 85000 / 24, tombol "Simpan Perubahan".

3. Dialog "Hapus buku?": teks "Buku 'Laskar Pelangi' akan dihapus permanen.", tombol "Batal" dan "Hapus" (merah). Di pojok kanan bawah ada toast hijau "Buku berhasil ditambahkan" dan toast merah "Gagal menyimpan: title wajib diisi".

4. Halaman "Customer" (menu Customer aktif), subjudul "Data pembeli toko", tombol "+ Tambah Customer". Kolom: ID, Nama, Email, Telepon, Alamat, Aksi. Nilai kosong ditampilkan "-" abu-abu. Data: Siti Nurhaliza / siti@mail.com / 081234567801 / Jl. Merdeka No. 10, Bandung; Rudi Hartono / rudi@mail.com / 081234567802 / Jl. Sudirman No. 45, Jakarta; Ayu Wulandari / ayu@mail.com / 081234567803 / Jl. Malioboro No. 7, Yogyakarta; Hendra Wijaya / - / 081234567806 / Jl. Ahmad Yani No. 3, Bekasi; Indah Sari / indah@mail.com / - / Jl. Gajah Mada No. 12, Medan; Joko Susilo / joko@mail.com / 081234567808 / -. Pagination "Halaman 1 dari 2 · 12 data".

5. Modal "Tambah Customer": Nama*, Email (hint "Opsional"), Telepon, Alamat (textarea). Contoh error di bawah Email: "Email tidak valid".

6. Halaman "User" (menu User aktif), subjudul "Akun staf toko", tombol "+ Tambah User". Kolom: ID, Nama, Email, Role, Dibuat, Aksi. Role berupa badge "admin" (ungu) dan "staff" (abu-abu). Tanpa kolom password. Data: Andi Pratama / andi@toko.id / admin; Budi Santoso / budi@toko.id / staff; Citra Lestari / citra@toko.id / staff; Dewi Anggraini / dewi@toko.id / staff; Eko Saputra / eko@toko.id / admin; semua dibuat "4 Des 2026". Pagination "Halaman 1 dari 1 · 5 data".

7. Modal "Tambah User": Nama*, Email*, Role* (segmented control admin/staff), Password* (dengan ikon mata, hint "Minimal 8 karakter"). Banner error merah di atas form: "Email sudah dipakai".

8. Modal "Edit User": terisi Budi Santoso / budi@toko.id / staff, Password kosong dan tidak wajib dengan hint "Kosongkan bila tidak ingin mengganti password", tombol "Simpan Perubahan".

9. Halaman Buku dalam keadaan kosong: ikon buku, "Belum ada data buku", tombol "+ Tambah Buku".

10. Halaman Buku dalam keadaan error: ikon peringatan merah, "Gagal memuat data. Server tidak bisa dihubungi.", tombol "Coba lagi". Indikator sidebar berubah menjadi titik merah "Server offline".
```

---

## Prompt 2: Form Tambah / Edit Buku

```
Buat layar modal "Tambah Buku" di atas halaman Daftar Buku (latar belakang diredupkan). Tetap dark mode, gaya sama dengan layar sebelumnya.

Field (tanda * berarti wajib):
- Judul * (text)
- Penulis * (text)
- Harga (Rp) * (angka bulat, contoh 85000, dengan prefix "Rp")
- Stok * (angka bulat, minimal 0)

Tampilkan satu contoh error validasi di bawah field Judul: teks merah kecil "Judul wajib diisi", dan border field menjadi merah.
Tombol di kanan bawah: "Batal" (sekunder) dan "Simpan" (hijau).

Buat juga variasi "Edit Buku" dengan field terisi data "Laskar Pelangi", "Andrea Hirata", 85000, 24, dan tombol "Simpan Perubahan".
```

---

## Prompt 3: Konfirmasi Hapus + Notifikasi

```
Tetap dark mode. Buat dialog konfirmasi hapus kecil di tengah layar: judul "Hapus buku?", teks "Buku 'Laskar Pelangi' akan dihapus permanen.", tombol "Batal" dan tombol merah "Hapus".

Buat juga contoh toast notifikasi di pojok kanan bawah: ikon centang hijau + "Buku berhasil ditambahkan". Sertakan variasi toast error berwarna merah: "Gagal menyimpan: title wajib diisi".
```

---

## Prompt 4: Daftar Customer

```
Buat halaman "Customer" dengan layout dan gaya dark mode yang sama (menu "Customer" aktif di sidebar). Subjudul "Data pembeli toko", tombol "+ Tambah Customer".

Tabel kolom: ID, Nama, Email, Telepon, Alamat, Aksi (Edit, Hapus). Bila email, telepon, atau alamat kosong, tampilkan tanda "-" berwarna abu-abu.

Data contoh:
1 | Siti Nurhaliza | siti@mail.com | 081234567801 | Jl. Merdeka No. 10, Bandung
2 | Rudi Hartono | rudi@mail.com | 081234567802 | Jl. Sudirman No. 45, Jakarta
3 | Ayu Wulandari | ayu@mail.com | 081234567803 | Jl. Malioboro No. 7, Yogyakarta
4 | Fajar Nugroho | fajar@mail.com | 081234567804 | Jl. Pemuda No. 21, Semarang
5 | Gita Permata | gita@mail.com | 081234567805 | Jl. Darmo No. 88, Surabaya
6 | Hendra Wijaya | - | 081234567806 | Jl. Ahmad Yani No. 3, Bekasi
7 | Indah Sari | indah@mail.com | - | Jl. Gajah Mada No. 12, Medan
8 | Joko Susilo | joko@mail.com | 081234567808 | -

Pagination: "Halaman 1 dari 2 · 12 data".
```

---

## Prompt 5: Form Customer

```
Buat modal "Tambah Customer" dengan gaya dark mode yang sama.

Field:
- Nama * (text)
- Email (opsional), dengan hint kecil "Opsional"
- Telepon (opsional)
- Alamat (opsional, textarea 3 baris)

Tampilkan contoh error di bawah Email: "Email tidak valid". Tombol "Batal" dan "Simpan".
```

---

## Prompt 6: Daftar User

```
Buat halaman "User" dengan layout dan gaya dark mode yang sama (menu "User" aktif). Subjudul "Akun staf toko", tombol "+ Tambah User".

Tabel kolom: ID, Nama, Email, Role, Dibuat, Aksi (Edit, Hapus).
- Role ditampilkan sebagai badge: "admin" (ungu) dan "staff" (abu-abu).
- Dibuat ditampilkan sebagai tanggal Indonesia, contoh "4 Des 2026".
- Jangan ada kolom password.

Data contoh:
1 | Andi Pratama | andi@toko.id | admin | 4 Des 2026
2 | Budi Santoso | budi@toko.id | staff | 4 Des 2026
3 | Citra Lestari | citra@toko.id | staff | 4 Des 2026
4 | Dewi Anggraini | dewi@toko.id | staff | 4 Des 2026
5 | Eko Saputra | eko@toko.id | admin | 4 Des 2026

Pagination: "Halaman 1 dari 1 · 5 data".
```

---

## Prompt 7: Form User

```
Buat modal "Tambah User" dengan gaya dark mode yang sama.

Field:
- Nama * (text)
- Email * (text)
- Role * (pilihan: admin / staff, sebagai segmented control atau dropdown)
- Password * (input password dengan ikon tampilkan/sembunyikan), hint "Minimal 8 karakter"

Tampilkan contoh error dari server sebagai banner merah di atas form: "Email sudah dipakai".

Buat juga variasi "Edit User": field terisi (Budi Santoso, budi@toko.id, staff), field Password kosong dan tidak wajib, dengan hint "Kosongkan bila tidak ingin mengganti password". Tombol "Simpan Perubahan".
```

---

## Prompt 8: State kosong, loading, dan error

```
Buat tiga variasi area tabel di halaman Buku dengan gaya dark mode yang sama:
1. Loading: baris tabel berupa skeleton abu-abu berkedip.
2. Kosong: ilustrasi sederhana/ikon buku, teks "Belum ada data buku", dan tombol "+ Tambah Buku".
3. Error: ikon peringatan merah, teks "Gagal memuat data. Server tidak bisa dihubungi.", dan tombol "Coba lagi".

Tampilkan juga indikator status server di sidebar dalam keadaan offline: titik merah + "Server offline".
```

---

## Prompt 9 (opsional): Versi HP

```
Tetap dark mode. Buat versi mobile dari halaman Daftar Buku: sidebar berubah menjadi bottom navigation (Buku, Customer, User), dan tabel berubah menjadi daftar kartu. Setiap kartu menampilkan judul (tebal), penulis, harga, stok atau badge "Habis", serta menu titik tiga untuk Edit dan Hapus.
```

---

## Pemetaan layar ke endpoint (untuk tahap koding nanti)

| Layar | Endpoint |
|---|---|
| Daftar Buku / Customer / User | `GET /books`, `/customers`, `/users` dengan `?page=&limit=` |
| Form Tambah | `POST /books`, `/customers`, `/users` |
| Form Edit (data awal) | `GET /{resource}/{id}`, lalu simpan dengan `PUT /{resource}/{id}` |
| Konfirmasi Hapus | `DELETE /{resource}/{id}` |
| Indikator status server | `GET /health` |
| Banner "Email sudah dipakai" | response `409` dari `POST/PUT /users` |
| Error di bawah field | response `400` (`{"error": "..."}`) |
