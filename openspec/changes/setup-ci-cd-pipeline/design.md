# Design

## Context

Motivasi ada di `proposal.md`; perilaku wajib ada di `specs/deployment-pipeline/spec.md`.

Keadaan sekarang:
- `deploy/deploy.sh` (API) sudah lengkap: `go vet`, `go test`, build linux/amd64, `scp`, lalu `ssh -t` menjalankan `sudo cp/install/mv` di `/opt/bookstore`, `sudo systemctl restart bookstore`, cek `/health` 10 detik, rollback ke `bookstore.prev` bila gagal.
- `deploy.sh` (UI, repo `slicing-bookstore`) menjalankan `npm test`, `npm run build`, kirim `dist/` lewat `tar | ssh`, lalu `sudo` menukar `dist` dengan `dist.prev`. Belum ada cek setelah tukar.
- Kedua script butuh password sudo user `fazza` (`ssh -t`), jadi tidak bisa jalan tanpa terminal.
- `api_test.go` di-skip bila `TEST_DATABASE_URL` kosong, jadi `deploy.sh` tidak pernah menjalankan test database.
- `/opt/bookstore` dan `/opt/slicing-bookstore` milik root. Service `bookstore` jalan sebagai user `bookstore` dengan `ProtectSystem=strict`.
- VPS Ubuntu 24.04, Postgres dari repo Ubuntu (versi 16), SSH hanya key, `ufw` membuka 22/80/443.
- Repo `slicing-bookstore` public dan berada di luar root OpenSpec ini; perubahannya dilakukan di repo itu sendiri.

## Goals / Non-Goals

**Goals:**
- Satu jalur deploy: workflow GitHub memanggil script deploy yang sama dengan yang dipakai dari laptop. Tidak ada logika deploy ganda.
- Tidak ada password sudo atau prompt di jalur deploy.
- Workflow cukup dibaca intern dari atas ke bawah: tanpa action pihak ketiga selain milik GitHub (`actions/checkout`, `actions/setup-go`, `actions/setup-node`).

**Non-Goals:**
- Migrasi skema otomatis, pemasangan `Caddyfile`, env, atau unit systemd dari pipeline.
- GitHub Environments dengan approval, staging, Docker image, artefak rilis.
- Membatasi IP asal SSH (IP runner GitHub berubah-ubah).

## Decisions

### 1. GitHub Actions, satu file `.github/workflows/ci.yml` per repo, dua job

```
on: push (main), pull_request
jobs:
  test    -> selalu jalan
  deploy  -> needs: test, if: push ke refs/heads/main
```

- **Kenapa:** dua job membuat status "test" dan "deploy" terpisah di GitHub, dan `needs` memastikan deploy hanya setelah test lulus. `if` pada event push ke `main` mencegah PR (termasuk dari fork, yang tidak mendapat secret) men-deploy.
- **Alternatif:** dua file (`ci.yml`, `deploy.yml` dengan `workflow_run`). Ditolak: lebih sulit dibaca dan statusnya terpisah dari commit.

### 2. Job deploy memanggil script deploy yang sudah ada

API: `./deploy/deploy.sh`. UI: `npm ci` lalu `./deploy.sh`. Host dari secret lewat env `DEPLOY_HOST`.

- **Kenapa:** jalur manual dan otomatis identik, rollback dan health check hanya ditulis sekali, dan perbaikan script langsung berlaku di keduanya.
- **Konsekuensi:** script menjalankan ulang `go vet`/`go test` (atau `npm test`/`build`) di job deploy. Ini hanya beberapa detik (test DB di-skip di sana karena sudah lulus di job `test`), jadi diterima.
- **Alternatif:** langkah deploy ditulis langsung di YAML. Ditolak karena menduplikasi logika rollback.

### 3. Test database memakai service container `postgres:16`

Job `test` API menjalankan Postgres sebagai service container dengan health check, menerapkan `schema.sql` dengan `psql` (sudah terpasang di runner `ubuntu-latest`), lalu `go test ./...` dengan `TEST_DATABASE_URL`. Versi 16 dipilih agar sama dengan VPS. Go dipasang dari `go-version-file: go.mod`.

### 4. User `deploy` yang memiliki folder aplikasi, sudo hanya untuk restart

```
/opt/bookstore            owner deploy:deploy (binary 755, dibaca service user bookstore)
/opt/slicing-bookstore    owner deploy:deploy (dibaca Caddy)
/etc/sudoers.d/deploy:    deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart bookstore
```

- Script memakai `sudo -n systemctl restart bookstore` (`-n`: gagal alih-alih meminta password) dan operasi file biasa tanpa sudo. `ssh -t` dihapus.
- User `deploy` tanpa password (`adduser --disabled-password`), login hanya lewat key. `authorized_keys`-nya berisi key CI dan key laptop pemilik.
- **Kenapa:** sudoers dengan argumen persis membuat satu-satunya hak root adalah restart service. Menulis binary tidak butuh root, karena binary dijalankan sebagai user `bookstore`, bukan root.
- **Alternatif ditolak:**
  - Key CI untuk user `fazza` + `NOPASSWD: ALL`: kebocoran key CI = root penuh.
  - Script install milik root yang dipanggil lewat sudo: tetap butuh validasi path dan symlink di sisi root, lebih banyak kode, lebih banyak celah.

### 5. SSH di runner: key dan host key dari secret

Langkah di job deploy menulis `DEPLOY_SSH_KEY` ke `~/.ssh/id_ed25519` (mode 600) dan `DEPLOY_KNOWN_HOSTS` ke `~/.ssh/known_hosts`. `ssh`/`scp` di script memakai default ini, jadi script tidak berubah untuk CI. Tidak memakai `StrictHostKeyChecking=no`.

Secret per repo:

| Secret | Isi |
|---|---|
| `DEPLOY_SSH_KEY` | private key ed25519 khusus CI (tanpa passphrase) |
| `DEPLOY_HOST` | `deploy@<ip>` |
| `DEPLOY_KNOWN_HOSTS` | output `ssh-keyscan -t ed25519 <ip>`, diverifikasi dengan fingerprint dari dalam VPS |

Satu key CI dipakai bersama kedua repo; private key tidak disimpan di laptop setelah dimasukkan ke secret.

### 6. Concurrency per repo

Job deploy memakai `concurrency: { group: deploy, cancel-in-progress: false }`. Deploy berjalan satu per satu; deploy yang sedang berjalan tidak pernah dibatalkan di tengah pasang/restart.

### 7. Cek UI setelah tukar folder

`deploy.sh` UI menambah `curl -fsS -o /dev/null localhost/app/` di VPS setelah `mv dist.tmp dist`. Bila gagal: kembalikan `dist.prev`, keluar dengan status gagal. Default `DEPLOY_HOST` API berubah menjadi `deploy@<ip-vps>`; UI tetap wajib `DEPLOY_HOST` (repo public).

## Risks / Trade-offs

- [Key CI bocor → orang lain bisa memasang binary yang jalan sebagai `bookstore` dan membaca database] → key hanya di GitHub secret, bukan di laptop; cabut dengan menghapus barisnya dari `/home/deploy/.ssh/authorized_keys`; dokumentasi rotasi di `docs/deploy.md`.
- [Kode yang butuh tabel/kolom baru ter-deploy sebelum `schema.sql` dipasang; `/health` tetap OK karena hanya ping DB] → aturan di `NOTES.md`: pasang skema di VPS sebelum merge ke `main`.
- [Tiga push beruntun: GitHub hanya menyimpan satu deploy yang menunggu, yang di tengah dibatalkan sebelum mulai] → diterima; VPS tetap berakhir di commit terbaru.
- [`/health` hijau tapi ada bug fungsional] → rollback manual tetap ada (`bookstore.prev`, `dist.prev`); test DB di CI mengurangi kemungkinannya.
- [Action GitHub dipin per major version (`@v4`), bukan SHA] → hanya action resmi GitHub; diterima untuk repo latihan.

## Migration Plan

1. VPS (manual, sekali): buat user `deploy`, pasang `authorized_keys` (key CI + key laptop), `/etc/sudoers.d/deploy` (cek `visudo -c`), `chown -R deploy:deploy /opt/bookstore /opt/slicing-bookstore`.
2. GitHub: isi tiga secret di kedua repo.
3. Ubah script deploy, uji deploy manual dari laptop sebagai `deploy@`.
4. Tambah workflow, push ke branch, buka PR: job `test` jalan, `deploy` di-skip. Merge: deploy jalan.

Rollback: matikan workflow di tab Actions (atau hapus file workflow). Deploy manual tetap jalan dengan script yang sama. Mengembalikan akses lama cukup `chown -R root:root` kedua folder dan `DEPLOY_HOST=fazza@<ip>` dengan script versi sebelumnya dari git.
