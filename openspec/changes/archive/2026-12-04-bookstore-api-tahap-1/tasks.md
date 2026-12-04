# Tasks

## 1. Setup proyek

- [x] 1.1 `go mod init` dengan versi Go >= 1.22, tambahkan `github.com/jackc/pgx/v5` dan `golang.org/x/crypto`; verifikasi `go mod tidy` dan `go build ./...` sukses
- [x] 1.2 Tulis `schema.sql` (tabel `users`, `books`, `customers` dengan constraint `UNIQUE`/`CHECK` sesuai design); verifikasi `psql -f schema.sql` jalan dua kali berturut-turut tanpa error
- [x] 1.3 Tulis `main.go`: baca `DATABASE_URL` (wajib, keluar dengan pesan jelas bila kosong) dan `ADDR` (default `:8080`), buat `pgxpool`, `http.Server` dengan timeout, dan graceful shutdown; verifikasi server start dan berhenti bersih dengan Ctrl+C
- [x] 1.4 Tulis `README.md`: prasyarat, cara menjalankan Postgres lokal, apply `schema.sql`, set env, `go run .`; verifikasi langkahnya bisa diikuti dari repo bersih

## 2. Konvensi HTTP dan health check

- [x] 2.1 Tulis `httpx.go`: `writeJSON`, `writeError` (format `{"error": ...}`), `decodeJSON` (dengan `MaxBytesReader` 1 MB), `parseID`, `parsePage` (default 1/10, maks 100, `400` bila tidak valid); verifikasi `httpx_test.go` lulus untuk kasus `abc`, `0`, `-1`, `limit=1000`
- [x] 2.2 Tambahkan `GET /health` (ping DB, `200`/`503`); verifikasi `curl localhost:8080/health` mengembalikan `{"status":"ok"}` dan `503` saat Postgres dimatikan
- [x] 2.3 Siapkan kerangka `api_test.go`: helper membuat mux + koneksi dari `TEST_DATABASE_URL` (skip bila kosong) + `TRUNCATE ... RESTART IDENTITY`; verifikasi `go test ./...` lulus dengan dan tanpa env tersebut

## 3. Books (resource contoh pertama)

- [x] 3.1 Tulis `books.go`: list, get, create, update, delete beserta validasi `title`/`author` wajib dan `price`/`stock` >= 0; daftarkan 5 route di `main.go`; verifikasi semua scenario di `specs/book-catalog` lewat test di `api_test.go`
- [x] 3.2 Tambahkan test pagination di `api_test.go` (15 buku, `page=2` berisi 5 item, `meta.total = 15`, halaman kosong berisi `[]`); verifikasi test lulus
- [x] 3.3 Tambahkan contoh `curl` untuk 5 endpoint books di `README.md`; verifikasi setiap perintah jalan terhadap server lokal

## 4. Customers

- [x] 4.1 Tulis `customers.go` dengan pola yang sama seperti `books.go` (`name` wajib, `email` opsional tetapi harus mengandung `@` bila diisi); daftarkan route; verifikasi scenario di `specs/customer-management` lewat test
- [x] 4.2 Tambahkan contoh `curl` customers di `README.md`; verifikasi perintahnya jalan

## 5. Users

- [x] 5.1 Tulis `users.go`: CRUD dengan hash bcrypt saat create, password opsional saat update, validasi role `admin`/`staff`, dan error unique `23505` dipetakan ke `409`; daftarkan route; verifikasi scenario di `specs/user-management` lewat test
- [x] 5.2 Tambahkan test bahwa body semua response user tidak mengandung `password` maupun `password_hash`, dan bahwa nilai di DB bukan password asli; verifikasi test lulus
- [x] 5.3 Tambahkan contoh `curl` users di `README.md`; verifikasi perintahnya jalan

## 6. Artefak deploy

- [x] 6.1 Tulis `deploy/bookstore.service` (`User=bookstore`, `EnvironmentFile=/etc/bookstore.env`, `Restart=on-failure`); verifikasi dengan `systemd-analyze verify` di VPS
- [x] 6.2 Tulis `deploy/Caddyfile` (reverse proxy ke `127.0.0.1:8080`, `basic_auth` sementara karena belum ada auth) dan `deploy/backup.sh` (`pg_dump` terkompresi, hapus yang > 7 hari); verifikasi `caddy validate` dan jalankan `backup.sh` sekali secara manual
- [x] 6.3 Tulis `docs/deploy.md`: hardening SSH, `ufw`, install Postgres, setup user/env/service, Caddy, cron backup, alur update dan rollback (sesuai design); verifikasi dokumen bisa diikuti dari VPS baru

## 7. Deploy dan verifikasi end-to-end

- [x] 7.1 Cross-compile (`CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bookstore`), deploy ke VPS mengikuti `docs/deploy.md`; verifikasi `curl https://<domain>/health` (atau `http://<ip>/health`) mengembalikan `200`
- [x] 7.2 Smoke test via internet: create, list, update, dan delete satu buku, customer, dan user; verifikasi status code sesuai spec dan port `8080`/`5432` tidak bisa diakses dari luar (`nc -zv <ip> 5432` gagal)
- [x] 7.3 Uji alur update dan rollback (deploy binary baru, lalu kembalikan ke `bookstore.prev`); verifikasi `/health` tetap `200` setelah masing-masing langkah
