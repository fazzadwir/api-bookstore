# Proposal

## Why

Halaman toko perlu menampilkan buku kepada pembeli yang belum punya akun. `GET /books` tidak cocok untuk itu: isinya termasuk buku `draft` dan jumlah stok, yang hanya untuk staf.

Change ini adalah tahap 2 di `docs/rencana-customer-side.md`.

## What Changes

- `GET /store/books`, `GET /store/books/{id}`, dan `GET /store/categories`, terbuka tanpa login dan hanya untuk membaca.
- Buku di toko memakai bentuk data sendiri. Field baru di `Book` tidak otomatis ikut terbuka.
- Swagger, `/docs`, dan README mengikuti.

## Capabilities

### New Capabilities

- `storefront`: katalog yang bisa dibuka pembeli tanpa login.

## Impact

- Kode: `store.go` baru. Query daftar buku di `books.go` dipisah menjadi `listBooks`, supaya dipakai bersama.
- Tidak ada perubahan database.
- Di luar cakupan: halaman tokonya, akun pembeli, keranjang, dan pesanan.
