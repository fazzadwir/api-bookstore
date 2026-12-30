# Proposal

## Why

Selama ini ada dua lapis login: akun server di Caddy (`admin` dan `dev`), lalu akun staf dengan token. Akun server dipasang saat API belum punya login sendiri. Sekarang keduanya hanya membuat bingung, jadi akun server dihapus dan akun staf menjadi satu-satunya cara masuk.

## What Changes

- **BREAKING**: API membalas `401` untuk request tanpa token, kecuali `/health`, `/docs`, `/swagger/`, `/covers/`, `/store/`, daftar, dan login.
- `/reset` hanya untuk token admin.
- `SEED_PASSWORD` mengganti password user contoh saat aplikasi mulai dan setiap reset, karena password aslinya tertulis di repo yang public.
- Pendaftaran ditutup sementara bila ada 100 akun baru dalam satu jam, karena terbuka untuk umum. Pendaftar langsung aktif sebagai `staff`, tanpa persetujuan admin. Database lama masih punya kolom `users.status`, yang tidak dibaca lagi.
- `deploy/Caddyfile` tanpa basic auth.

## Capabilities

### New Capabilities

- `staff-access`: siapa yang boleh memakai endpoint back office.

## Impact

- UI `slicing-bookstore` masih mengirim basic auth, jadi tidak bisa login sampai diubah ke token. Ubah UI dulu sebelum change ini masuk ke `main`.
- Urutan pasang di server: isi `SEED_PASSWORD` dan `JWT_SECRET`, pasang API baru, pastikan `/books` membalas 401, baru pasang Caddyfile. Rollback memakai urutan sebaliknya.
- Koneksi masih HTTP. HTTPS menyusul setelah ada domain.
