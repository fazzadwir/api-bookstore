# Design

## Decisions

### 1. Kolom baru opsional, dengan nilai awal yang aman

Semua kolom ditambah dengan `ADD COLUMN IF NOT EXISTS`. Teks memakai default `''`, angka dan kategori boleh `NULL`, dan `status` memakai default `published` supaya buku yang sudah ada tetap tampil.

### 2. PUT tidak menghapus data yang tidak dikirim

UI admin sekarang hanya mengirim `title`, `author`, `price`, dan `stock`. Kalau `PUT` mengganti semua kolom, setiap edit dari UI lama akan mengosongkan deskripsi dan kategori. Jadi kolom baru yang tidak ada di body dibiarkan seperti semula, dan dikosongkan hanya bila dikirim kosong atau `null`.

- **Alternatif:** endpoint `PATCH`. Ditolak dulu, karena UI harus diubah bersamaan.

### 3. Cover disimpan di disk, bukan di database

Database menyimpan nama file, dan gambarnya ada di `COVER_DIR`. Service jalan dengan `ProtectSystem=strict`, jadi foldernya dibuat lewat `StateDirectory=bookstore`.

- **Kenapa:** paling mudah dipahami intern, dan backup database tetap kecil.
- **Konsekuensi:** folder cover harus ikut dibackup.
- **Alternatif:** object storage. Lebih cocok bila server lebih dari satu, tetapi menambah biaya dan kredensial.

### 4. Upload diperiksa dari isinya

- Body berisi gambar langsung (`Content-Type: image/jpeg` atau `image/png`), bukan form multipart. `curl --data-binary @cover.jpg` cukup.
- Batas 2 MB dan 4000 x 4000 piksel. Ukuran piksel dicek dengan `image.DecodeConfig` sebelum gambar dibuka penuh.
- Jenis file ditentukan dari isi, bukan dari nama atau header.
- Nama file dibuat acak oleh server, jadi nama dari client tidak pernah dipakai sebagai path.
- File ditulis ke nama sementara lalu di-rename. Cover lama dihapus setelah database berhasil diubah.

### 5. Cover boleh dibuka tanpa login

`GET /covers/{file}` publik, karena tag `<img>` tidak bisa mengirim token dan pembeli memang akan melihatnya. Nama file acak dan berganti setiap upload, jadi boleh di-cache lama. Cover buku draft bisa dibuka oleh orang yang tahu alamat persisnya, dan itu diterima.

### 6. Pencarian memakai ILIKE

`q` dicocokkan ke judul, penulis, dan ISBN. Karakter `%` dan `_` dari client di-escape. Untuk ribuan buku ini cukup, dan full text search bisa menyusul.

`sort` hanya menerima nilai dari daftar tetap (`id`, `newest`, `title`, `price_asc`, `price_desc`), karena nama kolom tidak bisa dikirim sebagai parameter SQL.

### 7. Cover contoh dibuat sendiri dan tertanam di binary

20 cover contoh berupa gambar sederhana dengan judul dan penulis, di folder `seed_covers/`. `GET /covers/{file}` membacanya langsung dari binary, jadi tidak ada yang perlu disalin saat seed atau reset. Nama file hasil upload selalu 32 huruf acak, sehingga tidak pernah bentrok dengan cover contoh.

## Risks

- Reset menghapus cover hasil upload. File lain di `COVER_DIR` tidak disentuh.
- Upload dengan format yang tidak dikenal dibalas 415, ukuran file 413, dan ukuran piksel 400.
- Disk penuh: upload dibalas 500 dan cover lama tetap dipakai.
- Kategori yang masih punya buku tidak bisa dihapus: dibalas 409.
