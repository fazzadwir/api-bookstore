# Tasks

Repo kode: `/Users/fazza/Documents/Fazza/Code/slicing-bookstore`. Referensi desain: `stitch-export.html` di folder change ini. Cek manual memakai API lokal (`ALLOW_RESET=true go run .` di learn-api) dengan data `seed.sql`.

## 1. Setup repo

- [x] 1.1 Buat `slicing-bookstore` dengan `npm create vite@latest slicing-bookstore -- --template svelte`, `git init`, `.gitignore` berisi `node_modules` dan `dist`; verifikasi `npm install` dan `npm run build` lolos
- [x] 1.2 Pasang `tailwindcss` dan `@tailwindcss/vite`, hapus file contoh template (counter, logo, CSS bawaan); verifikasi `npm run build` lolos
- [x] 1.3 Set `base: '/app/'` dan proxy `/books`, `/customers`, `/users`, `/health` ke `http://localhost:8080` di `vite.config.js`; verifikasi `curl localhost:5173/health` saat `npm run dev` mengembalikan `{"status":"ok"}`
- [x] 1.4 Salin `stitch-export.html` ke `design/stitch-export.html` di repo baru sebagai referensi slicing; verifikasi file terbuka di browser dan menampilkan 11 layar

## 2. Fondasi tampilan

- [x] 2.1 Terjemahkan token `tailwind.config` export ke `@theme` di `src/app.css` (warna, spasi `gutter-*`, radius, `text-*` dengan line-height/weight, font, durasi/easing), tambahkan `<link>` Google Fonts dan Material Symbols serta `class="dark"` di `index.html`; verifikasi markup sidebar yang disalin dari export tampil identik dengan export di browser
- [x] 2.2 Tulis `src/lib/format.js` (`rupiah`, `tanggal`, `fieldFromError`) dan `src/lib/format.test.js`; verifikasi `npm test` (`node --test`) lolos (`85000` jadi `Rp85.000`, `2026-12-04T..` jadi `4 Des 2026`, `"title wajib diisi"` jadi `title`, pesan tanpa field jadi `null`)
- [x] 2.3 Tulis `src/lib/api.js` (`request`, `ApiError`, `204` jadi `null`, gagal jaringan jadi `status 0`); verifikasi di console browser `request('GET','/books/99999')` melempar `ApiError` dengan `status 404` dan `message "book not found"`
- [x] 2.4 Buat `App.svelte` + `Sidebar.svelte` dengan routing hash (`#/buku` default, `#/customer`, `#/user`) dan status server (cek `/health` saat dibuka dan tiap 15 detik); verifikasi menu aktif berpindah, reload tetap di halaman yang sama, dan mematikan API membuat sidebar menampilkan "Server offline" dalam 15 detik
- [x] 2.5 Buat `toast.svelte.js` + render toast di `App.svelte` (hijau/merah, pojok kanan bawah, hilang otomatis); verifikasi toast tampil sesuai layar "Hapus Buku & Toast" di export
- [x] 2.6 Buat `Modal.svelte` (backdrop, Escape menutup, fokus ke field pertama, tombol tutup ber-`aria-label`), `Pagination.svelte` (teks "Halaman X dari Y · N data", 10/20/50 per halaman, tombol nonaktif di ujung), dan `TableState.svelte` (skeleton, kosong, error + "Coba lagi"); verifikasi tampilannya sesuai layar export dan `docs/ui-prompt.md` Prompt 8

## 3. Halaman Buku

- [x] 3.1 `pages/Books.svelte`: tabel dari `GET /books?page=&limit=` dengan harga rupiah, badge "Habis", pagination, dan state loading/kosong/error; verifikasi dengan seed tampil "Halaman 1 dari 2 · 20 data", dan menghentikan API lalu reload menampilkan state error; "Coba lagi" memuat ulang setelah API hidup
- [x] 3.2 Modal Tambah/Edit Buku dengan validasi browser (Judul*, Penulis*, Harga* dan Stok* bilangan bulat >= 0), `POST`/`PUT` dengan angka, toast sukses, muat ulang daftar; error `400` di bawah field, `404` menutup modal + toast + muat ulang, `5xx`/jaringan jadi toast dan modal tetap terbuka; verifikasi tiap scenario "Tambah data", "Edit data", "Validasi form di browser", "Error dari server" di spec untuk buku
- [x] 3.3 Dialog Hapus Buku ("Buku '<judul>' akan dihapus permanen."), `DELETE`, toast, mundur ke halaman sebelumnya bila halaman jadi kosong; verifikasi "Batal" tidak mengirim request (tab Network) dan menghapus satu-satunya buku di halaman terakhir pindah ke halaman sebelumnya

## 4. Halaman Customer

- [x] 4.1 `pages/Customers.svelte`: tabel (ID, Nama, Email, Telepon, Alamat, Aksi) dengan "-" abu-abu untuk nilai kosong, pagination, dan state; verifikasi dengan seed tampil "Halaman 1 dari 2 · 12 data" dan customer tanpa email menampilkan "-"
- [x] 4.2 Modal Tambah/Edit Customer (Nama*, Email opsional dengan cek "@", Telepon, Alamat textarea) dan dialog Hapus dengan pola error yang sama seperti buku; verifikasi tambah, edit alamat, hapus, dan email "abc" menampilkan "Email tidak valid" tanpa request

## 5. Halaman User

- [x] 5.1 `pages/Users.svelte`: tabel (ID, Nama, Email, Role badge admin/staff, Dibuat, Aksi) tanpa kolom password; verifikasi dengan seed tampil 5 user dan tanggal dalam format "4 Des 2026"
- [x] 5.2 Modal Tambah User (Nama*, Email*, Role* segmented admin/staff, Password* 8–72 karakter dengan tombol tampilkan/sembunyikan) dan banner `409` "Email sudah dipakai"; verifikasi menambah user dengan email `budi@toko.id` menampilkan banner dan isian tetap ada
- [x] 5.3 Modal Edit User dengan Password kosong dan opsional (field `password` tidak dikirim bila kosong) dan dialog Hapus; verifikasi di tab Network body `PUT /users/{id}` tidak berisi `password` saat dikosongkan, dan berisi `password` saat diisi

## 6. Deploy dan dokumentasi

- [x] 6.1 Tulis `deploy.sh` di slicing-bookstore (test + build, upload `dist/` lewat `tar | ssh` ke `~/slicing-bookstore.new` di VPS, `sudo` pindah ke `/opt/slicing-bookstore/dist`, `DEPLOY_HOST` bisa diganti); verifikasi `bash -n deploy.sh` lolos
- [x] 6.2 Tambah blok `redir /app /app/` dan `handle_path /app/*` (file_server dari `/opt/slicing-bookstore/dist`) di dalam blok basic auth `learn-api/deploy/Caddyfile`; verifikasi `caddy adapt --config deploy/Caddyfile` lolos tanpa error
- [x] 6.3 Tulis `README.md` slicing-bookstore (prasyarat, `npm install`, jalankan API lalu `npm run dev`, buka `http://localhost:5173/app/`, `npm test`, deploy) dan tambah bagian "Deploy UI" di `learn-api/NOTES.md` (langkah pasang Caddyfile, folder `/opt/slicing-bookstore/dist`); verifikasi perintah README dijalankan ulang dari clone bersih dan berhasil

## 7. Cek integrasi

- [x] 7.1 Jalankan seluruh scenario `specs/admin-ui/spec.md` di browser terhadap API lokal setelah `POST /reset`; verifikasi semua lolos dan tidak ada error di console
- [x] 7.2 Bandingkan tiap halaman dan modal dengan layar yang sesuai di `design/stitch-export.html` (warna, spasi, font, ikon, teks); verifikasi tidak ada latar terang dan teks UI semuanya Bahasa Indonesia

## 8. Login

- [x] 8.1 Pindahkan blok `/app/` di `deploy/Caddyfile` ke luar `basic_auth` dan tambah `handle_errors 401` yang menghapus `WWW-Authenticate` untuk request dengan `X-Requested-With: bookstore-ui`; verifikasi dengan Caddy lokal: `/app/` 200 tanpa login, request UI tanpa login 401 tanpa `WWW-Authenticate`, `/docs` tetap 401 dengan `WWW-Authenticate`, `GET /reset` sebagai `dev` tetap 403
- [x] 8.2 Tambah `lib/auth.svelte.js`, header `Authorization` + `X-Requested-With` di `lib/api.js`, `lib/Login.svelte`, nama user + tombol Keluar di sidebar; verifikasi di browser lewat Caddy lokal: password salah memunculkan pesan, login admin dan dev berhasil, reload tetap masuk, Keluar kembali ke login, kredensial tidak valid memunculkan "Sesi berakhir"
- [x] 8.3 Jalankan ulang semua scenario CRUD lewat Caddy lokal dengan login; verifikasi semua lolos tanpa error console
- [x] 8.4 Tambah bagian Login dan `API_URL` di README slicing-bookstore, perbarui bagian Deploy UI di `learn-api/NOTES.md`; verifikasi isi sesuai perilaku yang diuji di 8.1–8.3

## Workflow follow-up

- Deploy ke VPS (langkah Migration Plan di design.md) setelah user setuju; butuh password sudo VPS.
- Push repo slicing-bookstore ke GitHub bila diinginkan nanti.
- Archive change setelah review.
