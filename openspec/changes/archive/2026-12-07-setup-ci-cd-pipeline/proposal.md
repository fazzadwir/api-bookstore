# Proposal

## Why

Saat ini test dan deploy hanya jalan kalau seseorang ingat menjalankan `./deploy/deploy.sh` dari laptop, memakai password sudo pribadi. Test yang memakai Postgres (`api_test.go`) bahkan tidak pernah jalan di `deploy.sh` karena butuh `TEST_DATABASE_URL`. Kedua repo (`api-bookstore` dan `slicing-bookstore`) sudah ada di GitHub, jadi GitHub Actions bisa menjalankan test di setiap push/PR dan men-deploy otomatis setiap kali `main` berubah, tanpa bergantung pada laptop tertentu.

## What Changes

- **CI di `api-bookstore`** (repo ini): workflow GitHub Actions yang menjalankan `go vet` dan `go test ./...` di setiap PR dan push ke `main`, termasuk test database memakai service container Postgres.
- **CI di `slicing-bookstore`**: workflow yang menjalankan `npm ci`, `npm test`, dan `npm run build` di setiap PR dan push ke `main`.
- **CD di kedua repo**: push ke `main` yang lolos CI langsung di-deploy ke VPS. Workflow memanggil script deploy yang sudah ada (`deploy/deploy.sh` dan `deploy.sh` di repo UI), jadi deploy manual dan otomatis memakai jalur yang sama.
- **User `deploy` di VPS**: login hanya dengan SSH key, pemilik `/opt/bookstore` dan `/opt/slicing-bookstore`, dan hanya boleh menjalankan satu perintah sudo: `systemctl restart bookstore`. Password sudo pribadi tidak lagi dibutuhkan untuk deploy.
- **Script deploy diubah** supaya berjalan tanpa password sudo dan tanpa terminal interaktif. Default host API menjadi `deploy@<ip>`. Deploy UI menambah cek `/app/` dan rollback otomatis bila gagal.
- **Secret di GitHub**: SSH private key khusus CI, alamat VPS, dan host key VPS (`known_hosts`). Tidak ada secret yang ditulis di repo.
- **Dokumentasi**: `NOTES.md` dan `docs/deploy.md` (setup user `deploy`, secret GitHub, rollback), README `slicing-bookstore`.

## Capabilities

### New Capabilities

- `deployment-pipeline`: cara perubahan kode diuji dan dipasang ke VPS: pemeriksaan otomatis di setiap PR/push, deploy otomatis dari `main` hanya setelah lolos, health check dan rollback, deploy tidak tumpang tindih, dan batas hak akses kredensial deploy.

### Modified Capabilities

(tidak ada; perilaku API dan UI tidak berubah)

## Impact

- learn-api (`api-bookstore`): file baru `.github/workflows/ci.yml`; ubah `deploy/deploy.sh`, `NOTES.md`, `docs/deploy.md`.
- `slicing-bookstore` (repo terpisah, di luar root OpenSpec ini): file baru `.github/workflows/ci.yml`; ubah `deploy.sh`, `README.md`.
- VPS: user baru `deploy`, file `/etc/sudoers.d/deploy`, kepemilikan `/opt/bookstore` dan `/opt/slicing-bookstore` pindah ke `deploy`. Setup ini manual satu kali.
- GitHub: tiga repository secret per repo (`DEPLOY_SSH_KEY`, `DEPLOY_HOST`, `DEPLOY_KNOWN_HOSTS`).
- Di luar cakupan: migrasi `schema.sql`, perubahan `Caddyfile`, env `/etc/bookstore.env`, dan unit systemd tetap dipasang manual; staging environment; branch protection; Docker; notifikasi selain email bawaan GitHub.
