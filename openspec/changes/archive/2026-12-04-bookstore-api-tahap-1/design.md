# Design

## Context

Repo masih kosong (greenfield). Pembaca utama kode adalah intern yang **baru belajar Go**, jadi struktur dan pilihan library dinilai dari satu hal: seberapa mudah dibaca dari atas ke bawah. Motivasi dan scope ada di `proposal.md`; perilaku yang wajib dipenuhi ada di `specs/`.

Kendala:
- Go >= 1.22 (dibutuhkan untuk routing `GET /books/{id}` di stdlib).
- PostgreSQL sebagai database, baik di lokal maupun di VPS.
- Deploy ke satu VPS Linux (Ubuntu/Debian) yang dikelola sendiri.

## Goals / Non-Goals

**Goals:**
- Kode yang bisa dibaca intern dalam satu sore: sedikit file, tanpa abstraksi tambahan.
- Satu pola CRUD yang sama persis untuk tiga resource, sehingga `books.go` bisa dipakai untuk memahami `users.go` dan `customers.go`.
- Deploy manual yang transparan, supaya setiap langkah di server dipahami.

**Non-Goals:**
- Arsitektur berlapis (service/repository/interface), dependency injection, ORM.
- Framework HTTP (Gin, Echo, Fiber).
- Tool migrasi. Cukup satu `schema.sql` sampai ada perubahan skema pertama.
- Docker, CI/CD, observability (metrics/tracing).

## Decisions

### 1. Layout flat, satu package `main`

```
learn-api/
  go.mod
  main.go          config dari env, koneksi DB, daftar route, start server, graceful shutdown
  httpx.go         helper: writeJSON, writeError, decodeJSON, parseID, parsePage
  users.go         5 handler users + SQL-nya
  books.go         5 handler books + SQL-nya
  customers.go     5 handler customers + SQL-nya
  schema.sql       CREATE TABLE IF NOT EXISTS untuk 3 tabel
  httpx_test.go    unit test helper (tanpa DB)
  api_test.go      test endpoint pakai httptest + Postgres asli
  deploy/
    bookstore.service   unit systemd
    Caddyfile           reverse proxy
    backup.sh           pg_dump harian
  docs/deploy.md   langkah deploy VPS
  README.md        cara jalan lokal + contoh curl
```

- **Kenapa:** pemula belum perlu memikirkan package dan import antar folder. Satu file per resource berarti SQL dan handler berada di layar yang sama.
- **Alternatif:** `cmd/` + `internal/handler` + `internal/repository`. Ditolak untuk tahap 1 karena menambah lompatan antar file tanpa manfaat di ukuran sekecil ini. Bisa direfactor nanti sebagai materi belajar tersendiri.

### 2. Router: `net/http` stdlib

`mux.HandleFunc("GET /books/{id}", getBook)` dan `r.PathValue("id")`. Tidak ada dependency router.
- **Alternatif:** chi/Gin. Ditolak karena stdlib sudah mencakup method + path param, dan intern sekaligus belajar API standar Go.

### 3. Database: `pgx/v5` (`pgxpool`) + SQL mentah

- Query ditulis apa adanya di handler. Scan manual ke struct.
- `pgx.ErrNoRows` diubah menjadi `404`. Untuk `PUT`/`DELETE` dipakai `RETURNING` atau `RowsAffected() == 0` untuk deteksi `404`.
- Email duplikat dideteksi dari error Postgres kode `23505` (unique violation) lalu diubah menjadi `409`. Constraint `UNIQUE` di database, bukan cek `SELECT` dulu, karena lebih benar saat ada request bersamaan dan kodenya lebih pendek.
- **Alternatif:** `database/sql` + `lib/pq` (lib/pq sudah maintenance mode), GORM (menyembunyikan SQL yang justru ingin dipelajari), sqlc (bagus, tapi menambah langkah generate). sqlc bisa diperkenalkan di tahap lanjut.

### 4. Skema

```
users      id BIGSERIAL PK, name TEXT NOT NULL, email TEXT NOT NULL UNIQUE,
           password_hash TEXT NOT NULL, role TEXT NOT NULL CHECK (role IN ('admin','staff')),
           created_at/updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
books      id, title TEXT NOT NULL, author TEXT NOT NULL,
           price BIGINT NOT NULL CHECK (price >= 0), stock INT NOT NULL CHECK (stock >= 0), timestamps
customers  id, name TEXT NOT NULL, email/phone/address TEXT NOT NULL DEFAULT '', timestamps
```

- `price` berupa `BIGINT` rupiah, bukan float, supaya tidak ada error pembulatan uang. Ini pelajaran penting sejak awal.
- `CHECK` constraint menjadi jaring pengaman kedua. Validasi utama tetap di handler supaya pesan errornya jelas (`400`).
- `updated_at = now()` di-set eksplisit di query `UPDATE`, tanpa trigger.

### 5. Password: `golang.org/x/crypto/bcrypt`

Cost default. Struct `User` tidak punya field hash, atau memakai `json:"-"`, sehingga tidak mungkin ikut ter-encode.

### 6. Konvensi HTTP (lihat `specs/api-conventions`)

- Body request dibatasi 1 MB dengan `http.MaxBytesReader`, sebagai perlindungan dasar di batas input.
- Error 500 di-log lengkap dengan `slog`, tetapi client hanya menerima `"internal server error"`.
- List memakai `LIMIT $1 OFFSET $2` + `SELECT COUNT(*)` terpisah. Slice diinisialisasi `[]T{}` supaya JSON berisi `[]` dan bukan `null`.
- Validasi ditulis manual dengan `if` biasa, tanpa library validator.

### 7. Config lewat env var

| Env | Default | Keterangan |
|---|---|---|
| `DATABASE_URL` | (wajib) | `postgres://user:pass@localhost:5432/bookstore` |
| `ADDR` | `:8080` | Di VPS diisi `127.0.0.1:8080` supaya hanya bisa diakses lewat Caddy |

Tidak ada file config dan tidak ada library `.env`. Di lokal cukup `export`, di VPS lewat `EnvironmentFile` systemd.

### 8. Server

`http.Server` dengan `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, dan graceful shutdown via `signal.NotifyContext` (SIGINT/SIGTERM). Tujuannya agar `systemctl restart` tidak memutus request di tengah jalan.

### 9. Test

- `httpx_test.go`: unit test `parseID` dan `parsePage` tanpa DB.
- `api_test.go`: membuat `mux` yang sama dengan `main`, lalu memanggilnya lewat `httptest`. Memakai Postgres asli dari `TEST_DATABASE_URL`. Bila env itu kosong, test di-`t.Skip`, jadi `go test ./...` tetap lulus di laptop tanpa DB. Tabel di-`TRUNCATE ... RESTART IDENTITY` di awal setiap test.
- Postgres lokal untuk dev/test: `docker run` satu baris atau Postgres hasil install biasa. Docker di sini hanya alat bantu lokal, bukan bagian dari deploy.

### 10. Deploy VPS: binary + systemd + Caddy

```
laptop                                   VPS (Ubuntu)
------                                   ----------------------------------------
CGO_ENABLED=0 GOOS=linux GOARCH=amd64    /opt/bookstore/bookstore      (binary)
go build -o bookstore        --scp-->    /etc/bookstore.env            (chmod 600, secret)
                                         systemd: bookstore.service    (User=bookstore)
                                                 |  127.0.0.1:8080
Internet --443--> Caddy (auto HTTPS) ----------+
                                         PostgreSQL (hanya localhost)
                                         cron: backup.sh -> pg_dump harian, simpan 7 hari
```

Urutan setup awal di server (detail di `docs/deploy.md`):
1. Buat user non-root dengan sudo, pasang SSH key, set `PasswordAuthentication no` dan `PermitRootLogin no`.
2. `ufw allow OpenSSH`, `ufw allow 80,443/tcp`, `ufw enable`.
3. Install PostgreSQL, buat role + database `bookstore`, lalu `psql -f schema.sql`.
4. Buat system user `bookstore`, folder `/opt/bookstore`, dan `/etc/bookstore.env`.
5. Pasang `bookstore.service`, lalu `systemctl enable --now bookstore`.
6. Install Caddy, pasang `Caddyfile` (`domain { reverse_proxy 127.0.0.1:8080 }`), lalu reload.
7. Pasang cron backup.

- **Alternatif:** Docker Compose (ditunda ke tahap berikutnya sebagai pembanding), Nginx + certbot (lebih banyak langkah daripada Caddy), Coolify/Dokploy (menyembunyikan hal yang ingin dipelajari).

## Risks / Trade-offs

- [Tanpa auth di tahap 1, siapa pun yang tahu URL bisa mengubah data] → Di VPS, akses dibatasi sementara dengan `basic_auth` di Caddy sampai tahap 2 selesai. Jangan isi data asli.
- [Satu package `main` akan terasa sesak saat resource bertambah] → Disengaja. Refactor ke package terpisah menjadi materi tersendiri setelah tahap 3.
- [`schema.sql` tanpa tool migrasi tidak bisa mengubah tabel yang sudah ada] → `CREATE TABLE IF NOT EXISTS` cukup untuk tahap 1. `goose` diperkenalkan saat perubahan skema pertama (tahap 2/3).
- [`OFFSET` lambat untuk data besar] → Tidak relevan untuk data latihan. Cursor pagination tidak perlu.
- [Test endpoint butuh Postgres asli] → Di-skip otomatis bila `TEST_DATABASE_URL` kosong. Test tetap memakai DB asli karena perilaku constraint (unique, check) ikut diuji.
- [Backup di disk yang sama dengan DB] → Cukup untuk latihan. Bila datanya sudah penting, salin juga ke luar VPS (object storage atau laptop).

## Migration Plan

Deploy pertama mengikuti urutan di Decision 10.

Update rutin:
1. Build binary baru di laptop.
2. `scp` ke `/opt/bookstore/bookstore.new`.
3. Di server: `mv bookstore bookstore.prev && mv bookstore.new bookstore && sudo systemctl restart bookstore`.
4. Cek `curl https://<domain>/health`.

Rollback: `mv bookstore.prev bookstore && sudo systemctl restart bookstore`.

## Resolved Questions

- **Domain:** belum ada, hanya IP publik. Caddy dijalankan sebagai `:80 { ... }` tanpa HTTPS. Saat domain tersedia, cukup ganti baris site di `Caddyfile` menjadi nama domain; HTTPS aktif otomatis tanpa mengubah kode. Selama masih HTTP, password `basic_auth` terkirim plaintext, jadi jangan simpan data asli.
- **OS/arsitektur:** Ubuntu 24.04. Arsitektur dicek di VPS dengan `uname -m`: `x86_64` berarti `GOARCH=amd64`, `aarch64` berarti `GOARCH=arm64`.
