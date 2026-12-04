# Design

## Context

- API: Go `net/http` di repo ini, tanpa CORS. Kontrak di `openspec/specs/` (list `{"data","meta"}`, error `{"error"}`, `400/404/409/500`). Pesan validasi API diawali nama field dalam bahasa Inggris: `title wajib diisi`, `email tidak valid`, `password minimal 8 karakter`.
- VPS: Caddy di port 80 memproxy ke `127.0.0.1:8080`. `/health` terbuka, path lain di balik basic auth (`admin`, `dev`). API belum punya endpoint login (tahap 2).
- Desain: `stitch-export.html` di folder change ini, 11 layar (Buku, Tambah/Edit/Hapus Buku + toast, Customer, Tambah Customer, User, Tambah/Edit User, Buku kosong, Buku error). Memakai Tailwind CDN v3 dengan token warna, spasi (`gutter-*`), radius, font (Alata, Instrument Sans, Red Hat Mono), dan Material Symbols. Layar yang tidak ada di export (skeleton loading, server offline, dialog hapus customer/user, edit customer) diturunkan dari `docs/ui-prompt.md` dengan komponen yang sama.
- Mesin: Node 24 dan npm tersedia.
- Kode baru ditulis di luar root OpenSpec ini: `/Users/fazza/Documents/Fazza/Code/slicing-bookstore`. Perubahan di learn-api hanya `deploy/Caddyfile` dan `NOTES.md`.

## Goals / Non-Goals

**Goals:**
- Slicing yang setia ke export: class Tailwind dari export bisa disalin hampir apa adanya.
- Sesedikit mungkin dependensi dan file, mudah dibaca intern.

**Non-Goals:**
- SSR, SEO, state management library, router library, TypeScript, test framework.
- Layout mobile khusus (Prompt 9). Layout cukup tidak rusak di layar sempit.

## Decisions

### 1. Svelte 5 + Vite (SPA), bukan SvelteKit
UI hanya 3 halaman di balik login, disajikan sebagai file statis. SvelteKit (adapter-static) menambah konvensi routing, `+page`/`+layout`, dan konfigurasi prerender yang tidak dibutuhkan. Template `npm create vite@latest -- --template svelte` (JavaScript) cukup.

### 2. Routing hash (`#/buku`, `#/customer`, `#/user`) tanpa library
Satu `$state` yang membaca `location.hash` dan listener `hashchange`. Alasan:
- Reload tetap di halaman yang sama tanpa aturan fallback di Caddy.
- Path SPA tidak bertabrakan dengan path API (`/books`, `/users`) pada origin yang sama.
Alternatif: `svelte-spa-router` (dependensi untuk 3 route) atau history API (butuh `try_files` di Caddy dan rawan bentrok dengan path API).

### 3. Tailwind v4 lewat `@tailwindcss/vite`, token dari export dipindah ke `@theme`
Config `tailwind.config` di export diterjemahkan ke `src/app.css`:
- warna `surface`, `primary`, `error`, `role-admin-*`, dll. menjadi `--color-*`
- `gutter-xs..xl`, `section`, `page-margin` menjadi `--spacing-*`
- `headline-lg`, `body-md`, dll. menjadi `--text-*` beserta `--line-height` dan `--font-weight`
- radius, font family, durasi/easing transisi menjadi `--radius-*`, `--font-*`, `--ease-*`
Dengan begitu class seperti `bg-surface-panel px-gutter-md text-body-md` dari export langsung berlaku. Font dan Material Symbols tetap dimuat dari Google Fonts lewat `<link>` di `index.html`, seperti di export.
Alternatif: CSS biasa tanpa Tailwind. Ditolak karena semua markup export harus ditulis ulang.

### 4. Satu modul API kecil di atas `fetch`
`src/lib/api.js` berisi `request(method, path, body)` yang:
- memakai path relatif (`/books?page=1&limit=10`), sehingga same-origin di dev dan di VPS
- mengembalikan JSON, atau `null` untuk `204`
- melempar `ApiError { status, message }` dengan `message` dari `{"error"}`; kegagalan jaringan menjadi `status = 0`, `message = "Server tidak bisa dihubungi"`
Tidak ada wrapper per resource; halaman memanggil `request` langsung.

### 5. Struktur komponen
```
src/
  App.svelte            sidebar + pilih halaman dari hash + Toasts
  app.css               Tailwind + @theme
  lib/api.js            request(), ApiError
  lib/format.js         rupiah(), tanggal(), fieldFromError(), kapital()
  lib/toast.svelte.js   daftar toast ($state) + toast()
  lib/crud.svelte.js    class Crud: load/pagination, buka form, simpan, hapus, pemetaan error
  lib/Sidebar.svelte    menu + status server (poll /health tiap 15 detik)
  lib/Modal.svelte      backdrop, Escape, fokus field pertama; dipakai form dan dialog hapus
  lib/Field.svelte      label + input + pesan error/hint
  lib/RowActions.svelte tombol Edit / Hapus di tiap baris
  lib/Pagination.svelte teks halaman, pilihan 10/20/50, Sebelumnya/Berikutnya
  lib/TableState.svelte skeleton / kosong / error + Coba lagi
  pages/Books.svelte    tabel + form buku
  pages/Customers.svelte
  pages/Users.svelte
```
Tiap halaman menulis tabel dan form-nya sendiri (field berbeda di tiap resource). Bagian yang sama persis di ketiganya (alur CRUD dan pemetaan error di `Crud`, modal, field, pagination, state tabel, toast) dipisah. Halaman hanya memberi `Crud` path, label, form kosong, validasi, dan body request. Alternatif: satu `ResourcePage` generik dengan config kolom/field. Ditolak: config-nya lebih sulit dibaca intern dibanding tiga file eksplisit.

### 6. Validasi dan pemetaan error
- Validasi di browser meniru aturan API (lihat spec "Validasi form di browser"), pesan Bahasa Indonesia dengan label UI ("Judul wajib diisi").
- Respons `400`: `fieldFromError()` membaca kata pertama pesan (`title`, `author`, `price`, `stock`, `name`, `email`, `role`, `password`) dan menaruh pesan di bawah field itu; selain itu jadi banner merah di form.
- `409` dari `/users`: banner "Email sudah dipakai".
- `404` saat edit/hapus: tutup modal, toast merah, muat ulang daftar.
- `0` (jaringan) dan `5xx`: toast merah "Gagal menyimpan: <pesan>", modal tetap terbuka.

### 7. Penyajian
- Vite `base: '/app/'`.
- Dev: `server.proxy` untuk `/books`, `/customers`, `/users`, `/health` ke `http://localhost:8080`. Buka `http://localhost:5173/app/`.
- VPS: `npm run build`, upload `dist/` ke `/opt/slicing-bookstore/dist`. Di `deploy/Caddyfile` learn-api, sejajar dengan `handle /health` (di luar `basic_auth`), ditambah:
  ```
  redir /app /app/
  handle_path /app/* {
      root * /opt/slicing-bookstore/dist
      file_server
  }
  ```
  File UI terbuka supaya halaman login bisa tampil; isinya hanya HTML/JS/CSS tanpa data.

### 7a. Login memakai akun basic auth Caddy
- Halaman login mengirim `GET /books?limit=1` dengan `Authorization: Basic <base64 user:pass>`: `200` = benar, `401` = salah.
- Kredensial disimpan di `sessionStorage` (`lib/auth.svelte.js`) dan ditambahkan `request()` ke setiap panggilan API. `401` di tengah sesi menghapus login dan menampilkan halaman login dengan pesan sesi berakhir.
- Browser memunculkan pop-up login bawaan untuk respons `401` yang membawa `WWW-Authenticate: Basic`. Karena itu setiap request UI mengirim `X-Requested-With: bookstore-ui`, dan Caddy menghapus header itu untuk request tersebut lewat `handle_errors 401`. `/docs` tetap memakai pop-up.
- Alternatif: membiarkan seluruh `/app/` di balik `basic_auth` (pop-up browser, tanpa halaman login). Ditolak karena user meminta layar login. Alternatif lain: login ke tabel `users` dengan JWT. Ditunda ke tahap 2 karena butuh endpoint baru di API.
- `slicing-bookstore/deploy.sh`: test + build, upload lewat `tar | ssh` (VPS tidak perlu rsync) ke folder sementara, lalu `sudo` pindah ke `/opt/slicing-bookstore/dist` (meniru pola `learn-api/deploy/deploy.sh`).

### 8. Pengecekan
- `src/lib/format.test.js` dijalankan dengan `npm test` (`node --test`, tanpa framework): `rupiah`, `tanggal`, `fieldFromError`.
- `npm run build` harus lolos.
- Cek manual di browser dengan data `seed.sql` mengikuti scenario di spec (lihat tasks).

## Risks / Trade-offs

- [Pesan validasi API berubah format sehingga kata pertama bukan nama field] → `fieldFromError` jatuh ke banner form; tidak ada pesan yang hilang.
- [Password terkirim tanpa enkripsi selama VPS belum HTTPS, dan tersimpan di `sessionStorage`] → sama dengan basic auth saat ini; pasang domain + HTTPS sebelum memakai data asli. `sessionStorage` hilang saat tab ditutup.
- [Akun basic auth diganti saat user sedang login] → request berikutnya `401`, UI kembali ke halaman login.
- [Google Fonts tidak bisa dimuat] → teks jatuh ke `sans-serif` dan ikon tampil sebagai nama ikon. Diterima untuk demo; self-host font bila diperlukan.
- [Akun `dev` bisa mengubah data lewat UI] → sama dengan akses API saat ini; dibatasi di tahap 2 (login + JWT).
- [Caddyfile dipasang manual dan bisa menimpa hash password] → ikuti langkah di `NOTES.md`: `caddy validate` dulu, jangan menimpa hash dengan placeholder.

## Migration Plan

1. Buat folder `/opt/slicing-bookstore/dist` di VPS.
2. Jalankan `./deploy.sh` dari repo slicing-bookstore.
3. Pasang Caddyfile baru (validate, copy, `systemctl reload caddy`).
4. Buka `http://<ip-vps>/app/`.

Rollback: kembalikan Caddyfile lama dan reload Caddy. API tidak tersentuh.
