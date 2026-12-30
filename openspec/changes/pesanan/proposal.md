# Proposal

## Why

Pembeli sudah bisa melihat buku dan punya akun, tetapi belum bisa membeli. Ini tahap 4 di `docs/rencana-customer-side.md`.

## What Changes

- Tabel baru `orders` dan `order_items`. Judul, harga, dan alamat disalin saat memesan.
- Pembeli bisa memesan, melihat pesanannya sendiri, dan membatalkan sebelum dibayar.
- Admin melihat semua pesanan dan mengubah statusnya. Pembayaran disimulasikan.
- Buku dan customer yang punya pesanan tidak bisa dihapus (`409`).

## Capabilities

### New Capabilities

- `orders`: pesanan, stok, dan statusnya.

### Modified Capabilities

- `book-catalog`: menghapus buku yang pernah dipesan.
- `customer-management`: menghapus customer yang punya pesanan.

## Impact

- `schema.sql` harus dipasang sebelum API baru. Isinya hanya tabel baru, jadi API lama tetap jalan. Setelah ada pesanan, API lama membalas `500` saat menghapus buku atau customer yang punya pesanan.
- Belum ada: ongkos kirim, nomor resi, pembatalan otomatis, dan payment gateway.
