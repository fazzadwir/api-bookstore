# Proposal

## Why

Intern pemula butuh proyek API nyata yang kecil, mudah dipahami, dan bisa dideploy sendiri ke VPS. Studi kasus toko buku dipilih karena domainnya familiar. Tahap 1 sengaja dibatasi ke CRUD dasar tanpa auth supaya intern fokus ke pola inti: routing, JSON, validasi, SQL, dan status code HTTP.

## What Changes

- Proyek Go baru (greenfield) berupa REST API JSON untuk toko buku.
- CRUD untuk tiga resource terpisah: `users` (staf toko), `books` (katalog buku), `customers` (pembeli).
- Setiap resource punya: list dengan pagination, detail by id, create, update, delete.
- Konvensi API bersama: format error JSON, format list + meta pagination, endpoint `GET /health`.
- Password user disimpan sebagai hash dan tidak pernah dikembalikan di response.
- Panduan deploy ke VPS: binary + systemd + Caddy (HTTPS otomatis) + PostgreSQL, termasuk hardening dasar dan backup.

Ditunda ke tahap berikutnya (di luar change ini):
- Tahap 2: login + JWT, pembatasan akses berdasarkan role.
- Tahap 3: orders (customer membeli buku, stok berkurang, pakai DB transaction).
- Docker Compose dan CI/CD (GitHub Actions).
- Search/filter pada list.

## Capabilities

### New Capabilities
- `api-conventions`: Aturan bersama semua endpoint — format response list + pagination, format error, validasi id, health check.
- `user-management`: CRUD data staf toko (users), termasuk email unik dan penyimpanan password yang aman.
- `book-catalog`: CRUD katalog buku dengan validasi harga dan stok.
- `customer-management`: CRUD data pembeli (customers).

### Modified Capabilities
- (tidak ada — proyek baru)

## Impact

- Kode baru: aplikasi Go di root repo (`go.mod`, kode handler, `schema.sql`).
- Dependency baru: driver PostgreSQL `pgx`, `golang.org/x/crypto/bcrypt`.
- Infrastruktur: satu VPS Linux dengan PostgreSQL, Caddy, dan systemd service.
- Dokumentasi: `README.md` (cara jalan lokal) dan `docs/deploy.md` (langkah deploy VPS).
- Asumsi: repo ini adalah **repo referensi** (kode lengkap untuk dibaca intern). Versi latihan (kerangka + TODO) bisa diturunkan nanti.
