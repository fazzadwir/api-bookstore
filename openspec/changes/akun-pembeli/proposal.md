# Proposal

## Why

Pembeli butuh akun sendiri supaya nanti bisa memesan buku dan alamatnya tidak perlu diisi ulang. Ini tahap 3 di `docs/rencana-customer-side.md`.

## What Changes

- Pembeli bisa daftar, login, logout, melihat dan mengubah profil, serta mengganti password lewat `/store/auth/` dan `/store/me`.
- Akun disimpan di tabel `customers`, dengan kolom baru `password_hash` dan `token_version`. Customer yang dicatat staf tetap ada, hanya tanpa akun.
- Token pembeli berisi `aud: store`. Token staf tidak berubah, jadi staf yang sedang login tidak perlu login ulang.
- `GET /customers` menampilkan `has_account`.
- `/store/` tidak lagi terbuka seluruhnya: hanya buku, kategori, daftar, dan login.

## Capabilities

### New Capabilities

- `buyer-account`: akun, profil, dan token pembeli.

### Modified Capabilities

- `customer-management`: aturan email untuk customer yang punya akun.
- `staff-access`: daftar endpoint yang terbuka.

## Impact

- `schema.sql` harus dipasang sebelum API baru. Kolomnya punya nilai awal, jadi API lama tetap jalan.
- Belum ada: verifikasi email, lupa password, dan mengubah email sendiri. Ketiganya butuh layanan pengirim email.
- Password dan alamat pembeli dikirim lewat jaringan, jadi HTTPS wajib ada sebelum dipakai pembeli sungguhan.
