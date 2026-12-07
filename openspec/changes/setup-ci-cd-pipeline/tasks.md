# Tasks

Repo UI: `/Users/fazza/Documents/Fazza/Code/slicing-bookstore`. Langkah bertanda **(pemilik)** butuh password sudo VPS, jadi dijalankan pemilik di terminal sendiri; agent menyiapkan perintahnya di `docs/deploy.md`. Secret GitHub diisi dengan `gh secret set` (gh sudah login).

## 1. Akses deploy di VPS

- [x] 1.1 Tambah bagian "User deploy untuk CI/CD" di `docs/deploy.md`: buat key CI di folder sementara (`ssh-keygen -t ed25519 -N '' -C github-actions`), `sudo adduser --disabled-password --gecos '' deploy`, isi `/home/deploy/.ssh/authorized_keys` (key CI + key laptop, mode 700/600, owner deploy), tulis `/etc/sudoers.d/deploy` lewat `sudo visudo -f`, `sudo visudo -c`, `sudo chown -R deploy:deploy /opt/bookstore /opt/slicing-bookstore`, cara cabut/rotasi key; verifikasi setiap perintah di dokumen bisa disalin apa adanya (tanpa placeholder selain `<ip>`)
- [x] 1.2 **(pemilik)** Jalankan langkah 1.1 di VPS; verifikasi dari laptop: `ssh deploy@<ip-vps> 'sudo -n systemctl restart bookstore && curl -fsS localhost:8080/health'` mencetak `{"status":"ok"}`, `ssh deploy@<ip-vps> 'sudo -n whoami'` ditolak, dan `ssh deploy@<ip-vps> 'touch /opt/bookstore/x /opt/slicing-bookstore/x && rm /opt/bookstore/x /opt/slicing-bookstore/x'` berhasil
- [x] 1.3 Isi secret `DEPLOY_SSH_KEY` (dari file private key CI), `DEPLOY_HOST` (`deploy@<ip-vps>`), `DEPLOY_KNOWN_HOSTS` (`ssh-keyscan -t ed25519 <ip-vps>`, fingerprint dicocokkan dengan `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub` di VPS) ke repo `fazzadwir/api-bookstore` dan `fazzadwir/slicing-bookstore` memakai `gh secret set ... < file`, lalu hapus private key CI dari laptop; verifikasi `gh secret list -R <repo>` di kedua repo menampilkan tiga nama secret dan file private key sudah tidak ada

## 2. Script deploy API tanpa sudo password

- [x] 2.1 Ubah `deploy/deploy.sh`: default `HOST` jadi `deploy@<ip-vps>`, `ssh -t` jadi `ssh`, operasi file di `/opt/bookstore` tanpa `sudo`, restart memakai `sudo -n systemctl restart bookstore` (termasuk saat rollback), komentar header diperbarui; verifikasi `bash -n deploy/deploy.sh` lolos dan `./deploy/deploy.sh` dari laptop selesai dengan "OK: versi baru jalan" tanpa prompt password
- [x] 2.2 Uji rollback: deploy build yang sengaja gagal start (perubahan lokal sementara yang tidak di-commit: `log.Fatal("uji rollback")` di awal `main()`), lalu pastikan script mencetak "Rollback selesai", keluar dengan kode 1, dan `curl http://<ip-vps>/health` tetap `200`; kembalikan perubahan lokal sesudahnya
- [x] 2.3 Perbarui `NOTES.md` (bagian Deploy, Mesin deploy baru, Rollback manual): deploy memakai user `deploy` tanpa password sudo, key laptop baru didaftarkan ke `/home/deploy/.ssh/authorized_keys`, password sudo `fazza` hanya untuk perubahan manual (schema, Caddyfile, env, unit), rollback manual tanpa `sudo` kecuali restart; verifikasi tidak ada lagi kalimat "Password sudo VPS diminta" di `NOTES.md` dan `docs/deploy.md`

## 3. Pipeline API (`api-bookstore`)

- [x] 3.1 Tulis `.github/workflows/ci.yml`: trigger `push` ke `main` + `pull_request`; job `test` dengan service `postgres:16` (health check `pg_isready`), `actions/setup-go` dari `go.mod`, `psql -f schema.sql`, `go vet ./...`, `go test ./...` dengan `TEST_DATABASE_URL`; job `deploy` (`needs: test`, `if` push ke `refs/heads/main`, `concurrency: {group: deploy, cancel-in-progress: false}`) yang menulis `~/.ssh/id_ed25519` (600) dan `~/.ssh/known_hosts` dari secret lalu menjalankan `./deploy/deploy.sh` dengan `DEPLOY_HOST`; verifikasi file lolos `actionlint` (bila terpasang) atau `python3 -c 'import yaml,sys;yaml.safe_load(open(sys.argv[1]))'`, dan `grep -E '157\.20|BEGIN OPENSSH'` di file workflow kosong
- [x] 3.2 Push ke branch baru dan buka PR; verifikasi di `gh pr checks` job `test` lulus, log `go test` menunjukkan test di `api_test.go` jalan (`go test -v` atau tidak ada pesan "TEST_DATABASE_URL kosong"), dan job `deploy` berstatus skipped
- [x] 3.3 Buat commit percobaan di branch yang membuat satu test gagal, push; verifikasi job `test` gagal di PR, lalu revert commit itu
- [x] 3.4 Tambah bagian "Pipeline" di `NOTES.md` dan `docs/deploy.md` (alur `push main -> test -> deploy`, tempat melihat log di tab Actions, cara mematikan workflow, aturan: pasang `schema.sql` di VPS sebelum merge ke `main`); verifikasi tautan dan nama secret di dokumen sama dengan workflow

## 4. Pipeline UI (`slicing-bookstore`)

- [x] 4.1 Ubah `deploy.sh`: `ssh -t` jadi `ssh`, operasi di `/opt/slicing-bookstore` tanpa `sudo`, setelah `mv dist.tmp dist` cek `curl -fsS -o /dev/null localhost/app/`; bila gagal kembalikan `dist.prev` dan `exit 1`; verifikasi `bash -n deploy.sh` lolos dan `DEPLOY_HOST=deploy@<ip-vps> ./deploy.sh` dari laptop selesai tanpa prompt password, lalu `http://<ip-vps>/app/` tetap bisa login
- [x] 4.2 Tulis `.github/workflows/ci.yml` di repo UI: trigger sama; job `test` dengan `actions/setup-node` (Node 24, cache npm), `npm ci`, `npm test`, `npm run build`; job `deploy` dengan pola SSH, `if`, dan `concurrency` yang sama seperti 3.1, lalu `npm ci` dan `./deploy.sh`; verifikasi YAML valid dan tidak ada IP maupun key di file
- [x] 4.3 Perbarui `README.md` repo UI: deploy otomatis dari `main`, tiga secret yang dibutuhkan (tanpa nilainya), deploy manual memakai `DEPLOY_HOST=deploy@<ip>`; verifikasi README tidak memuat IP VPS
- [x] 4.4 Push ke branch baru, buka PR di `slicing-bookstore`; verifikasi `gh pr checks` job `test` lulus dan `deploy` skipped

## 5. Integrasi

- [ ] 5.1 Merge PR API ke `main`; verifikasi di tab Actions job `deploy` lulus, log berisi "OK: versi baru jalan", dan `curl http://<ip-vps>/health` merespons `200`
- [ ] 5.2 Merge PR UI ke `main`; verifikasi job `deploy` lulus dan `http://<ip-vps>/app/` menampilkan versi baru (cek nama file asset di `index.html` berubah) serta login `admin` menampilkan daftar buku
- [ ] 5.3 Push dua commit kecil (mis. komentar) ke `main` API berturut-turut; verifikasi deploy kedua menunggu deploy pertama selesai (status "Waiting"/pending di tab Actions) dan keduanya lulus
- [ ] 5.4 Cek batas akses: `ssh deploy@<ip-vps> 'sudo -n systemctl restart caddy'` ditolak, dan `grep -rE '157\.20\.254\.30|PRIVATE KEY' .github` di kedua repo kosong

## Workflow follow-up

- Archive change ini setelah semua task selesai dan pipeline sudah dipakai untuk minimal satu deploy nyata.
