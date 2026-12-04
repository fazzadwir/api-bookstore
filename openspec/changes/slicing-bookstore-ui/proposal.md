# Proposal

## Why

Bookstore API tahap 1 sudah jalan, tapi satu-satunya cara mencobanya adalah halaman `/docs` (tester endpoint) atau `curl`. Desain "Bookstore Admin" sudah jadi di Google Stitch (11 layar, dark mode), sehingga sekarang bisa dibuat demo UI sungguhan yang memanggil API asli. Demo ini menunjukkan alur lengkap layar ke endpoint, dan menjadi contoh slicing desain ke Svelte untuk intern.

## What Changes

- Repo baru terpisah `slicing-bookstore` di `/Users/fazza/Documents/Fazza/Code/slicing-bookstore` (lokal + `git init`, belum di-push ke GitHub).
- Web app Svelte (Svelte 5 + Vite, SPA) hasil slicing export Stitch (`stitch-export.html` di folder change ini) dengan Tailwind dan token warna, font, radius yang sama.
- Halaman Buku, Customer, User: daftar dengan pagination, tambah, edit, hapus, semuanya memanggil API sungguhan (tanpa data dummy di UI).
- State loading, kosong, error, indikator server online/offline (`GET /health`), toast sukses/gagal, error validasi dari response `400`, banner `409` untuk email user yang sudah dipakai.
- Akses API same-origin: saat dev lewat proxy Vite ke `localhost:8080`; saat demo, hasil build statis disajikan Caddy di VPS pada path `/app/`.
- Halaman login yang memakai akun basic auth Caddy yang sudah ada (`admin`, `dev`); API tahap 1 belum punya endpoint login.
- Perubahan kecil di repo ini (learn-api): `deploy/Caddyfile` menambah blok penyaji `/app/`. Kode Go API tidak berubah.

## Capabilities

### New Capabilities

- `admin-ui`: web app admin toko buku (Svelte) yang mengelola buku, customer, dan user lewat Bookstore API, termasuk layout, navigasi, status server, umpan balik error, dan cara UI disajikan.

### Modified Capabilities

(tidak ada; perilaku API tidak berubah)

## Impact

- Repo baru: `slicing-bookstore` (Node 24, npm, dependensi: `svelte`, `vite`, `@sveltejs/vite-plugin-svelte`, `tailwindcss`, `@tailwindcss/vite`).
- learn-api: `deploy/Caddyfile` (blok `/app/` tanpa basic auth, `handle_errors 401` untuk request UI), `NOTES.md` (cara deploy UI). Caddyfile tidak ikut `deploy.sh`, jadi dipasang manual di VPS sesuai NOTES.md.
- VPS: folder statis baru, misalnya `/opt/slicing-bookstore/dist`.
- Di luar cakupan: login/JWT (tahap 2), pesanan (tahap 3), CORS di API, layar versi HP (Prompt 9 tidak ada di export Stitch), push ke GitHub.
