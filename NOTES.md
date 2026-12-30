# Catatan: alur kerja dan deploy

Setup awal server ada di [docs/deploy.md](docs/deploy.md). Catatan ini untuk pekerjaan sehari-hari.

## Alur perubahan

```
ubah kode di laptop  ->  cek lokal  ->  PR  ->  merge ke main  ->  GitHub Actions: test + deploy  ->  live di http://<ip-vps>
```

Deploy manual dari laptop (`./deploy/deploy.sh`) tetap bisa dan memakai script yang sama dengan pipeline.

### 1. Cek di lokal

```sh
export DATABASE_URL=postgres://localhost:5432/bookstore
ALLOW_RESET=true go run .
# buka http://localhost:8080/docs
```

Opsional, jalankan semua test termasuk yang memakai database:

```sh
TEST_DATABASE_URL=postgres://localhost:5432/bookstore_test go test ./...
```

### 2. Deploy

Normalnya cukup merge ke `main` (lihat "Pipeline" di bawah). Deploy manual dari laptop:

```sh
./deploy/deploy.sh
```

Yang dilakukan script ini:

1. `go vet` dan `go test`. Kalau gagal, deploy berhenti.
2. Build binary linux/amd64.
3. Upload ke VPS.
4. Simpan versi lama sebagai `bookstore.prev`, pasang versi baru, lalu restart.
5. Cek `/health`. Kalau gagal, otomatis rollback ke versi lama.

Script login sebagai user `deploy` (bukan `fazza`), jadi tidak ada prompt password. User ini hanya bisa menulis `/opt/bookstore` dan `/opt/slicing-bookstore` serta menjalankan `sudo systemctl restart bookstore`. Setupnya di [docs/deploy.md](docs/deploy.md) langkah 10.

### 3. Cek hasil

```sh
curl http://<ip-vps>/health
```

Lalu buka `http://<ip-vps>/docs`.

## Pipeline (GitHub Actions)

Kedua repo (`api-bookstore` dan `slicing-bookstore`) punya `.github/workflows/ci.yml`:

```
PR / push branch  ->  job test (vet + test, atau npm test + build)
push ke main      ->  job test  ->  job deploy (./deploy/deploy.sh atau ./deploy.sh)
```

- Job `test` API memakai Postgres 16 sementara, jadi test di `api_test.go` ikut jalan (tidak di-skip).
- Job `deploy` hanya jalan untuk push ke `main` setelah `test` lulus. PR tidak pernah men-deploy.
- Deploy berjalan satu per satu (`concurrency: deploy`). Kalau ada beberapa push beruntun, yang di tengah bisa dilewati, tetapi VPS selalu berakhir di commit terbaru.
- Log: tab **Actions** di GitHub, atau `gh run list` lalu `gh run view <id> --log-failed`.
- Matikan sementara: tab Actions > workflow `ci` > **Disable workflow** (atau `gh workflow disable ci -R <repo>`). Deploy manual tetap bisa.
- Secret per repo: `DEPLOY_SSH_KEY`, `DEPLOY_HOST`, `DEPLOY_KNOWN_HOSTS`. Cara membuat dan mengganti: [docs/deploy.md](docs/deploy.md) langkah 10.

**Aturan:** pipeline tidak memasang `schema.sql`. Bila PR butuh tabel atau kolom baru, pasang skemanya di VPS **sebelum** merge ke `main`. Kalau tidak, deploy tetap lolos (`/health` hanya mengecek koneksi database), tetapi endpoint yang memakai tabel baru langsung error.

## Yang ikut ter-deploy

Hanya isi binary:

- semua file `.go`
- `docs/index.html` (halaman docs)
- `seed.sql` (data untuk tombol reset)

## Yang TIDAK ikut ter-deploy (pasang manual di VPS)

| Kalau mengubah | Yang dilakukan |
|---|---|
| `schema.sql` (tabel atau kolom baru) | Jalankan `psql ... -f schema.sql` di VPS **sebelum** deploy. Aman diulang: tabel dan kolom baru ditambahkan, data yang ada tidak dihapus |
| `deploy/Caddyfile` | `scp` ke VPS, `caddy validate`, `sudo cp` ke `/etc/caddy/Caddyfile`, lalu `sudo systemctl reload caddy`. File ini tidak punya basic auth, jadi versi API yang menolak request tanpa token harus sudah jalan lebih dulu |
| Env (`/etc/bookstore.env`) | Edit langsung di VPS, lalu `sudo systemctl restart bookstore` |
| `deploy/bookstore.service` | `sudo cp` ke `/etc/systemd/system/`, `sudo systemctl daemon-reload`, lalu `sudo systemctl restart bookstore` |

## Deploy UI (repo slicing-bookstore)

UI admin Svelte ada di repo terpisah, `slicing-bookstore`. Caddy menyajikannya sebagai file statis di `http://<ip-vps>/app/`.

**Belum cocok dengan API versi ini:** UI masih mengirim basic auth, sedangkan API sekarang meminta token login. UI perlu diubah dulu (login lewat `/auth/login`, lalu kirim `Authorization: Bearer`) sebelum versi ini masuk ke `main`, karena `main` langsung ter-deploy.

Sekali saja, pasang blok `/app/` di Caddyfile:

```sh
# dari laptop
scp deploy/Caddyfile fazza@<ip-vps>:~/Caddyfile.new
ssh fazza@<ip-vps>

# di VPS: harus 401. Kalau 200, API-nya belum menolak request tanpa token, jadi jangan lanjut
curl -s -o /dev/null -w '%{http_code}\n' localhost:8080/books
caddy validate --config ~/Caddyfile.new
sudo cp /etc/caddy/Caddyfile /etc/caddy/Caddyfile.prev
sudo cp ~/Caddyfile.new /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

Setiap update UI cukup merge ke `main` di repo `slicing-bookstore`; GitHub Actions menjalankan test, build, dan deploy. Deploy manual dari folder `slicing-bookstore` (butuh `DEPLOY_HOST`, lihat "Mesin deploy baru"):

```sh
./deploy.sh
```

Cek: buka `http://<ip-vps>/app/`, masuk dengan akun staf, lalu pastikan daftar buku tampil. Password salah harus memunculkan pesan di halaman login, bukan pop-up browser. Login sebagai `staff`: menambah buku berhasil, sedangkan menambah user ditolak dengan `403`.

Rollback UI (sebagai `deploy`, tanpa sudo): `ssh deploy@<ip-vps> 'cd /opt/slicing-bookstore && rm -rf dist && mv dist.prev dist'`. Rollback Caddyfile: `sudo cp /etc/caddy/Caddyfile.prev /etc/caddy/Caddyfile && sudo systemctl reload caddy`.

## Mesin deploy baru

Mesin yang hanya untuk coding cukup mengikuti README ("Setup di mesin baru"); deploy berjalan dari GitHub Actions. Mesin yang juga dipakai untuk deploy manual atau mengubah VPS butuh tiga hal tambahan.

### 1. SSH key

VPS hanya menerima login SSH memakai key (password ditolak), jadi `ssh-copy-id` tidak bisa dipakai. Daftarkan key mesin baru dari mesin yang sudah punya akses, ke dua user: `deploy` (untuk deploy) dan `fazza` (untuk pekerjaan yang butuh sudo):

```sh
# di mesin baru
ls ~/.ssh/id_ed25519.pub || ssh-keygen -t ed25519
cat ~/.ssh/id_ed25519.pub            # salin satu baris ini

# di mesin lama (yang sudah bisa ssh)
KEY='ssh-ed25519 AAAA...isi-key... nama@mesin-baru'
echo "$KEY" | ssh fazza@<ip-vps> 'cat >> ~/.ssh/authorized_keys'
echo "$KEY" | ssh deploy@<ip-vps> 'cat >> ~/.ssh/authorized_keys'

# cek dari mesin baru
ssh fazza@<ip-vps> hostname     # harus menampilkan: web-porto
ssh deploy@<ip-vps> hostname    # harus menampilkan: web-porto
```

Bila mesin tidak dipakai lagi, hapus barisnya dari `~/.ssh/authorized_keys` milik kedua user di VPS.

### 2. Alamat VPS

Kedua repo public, jadi alamat VPS tidak ditulis di repo mana pun (di dokumen ini ditulis `<ip-vps>`). Ambil IP-nya dari password manager, lalu simpan di shell:

```sh
echo 'export DEPLOY_HOST=deploy@<ip-vps>' >> ~/.zshrc
```

`./deploy/deploy.sh` (repo ini) dan `./deploy.sh` (repo UI) membaca alamat itu dan berhenti bila kosong.

### 3. Secret dari password manager

Tidak ada di repo mana pun:

| Secret | Dipakai saat |
|---|---|
| Password sudo user `fazza` di VPS | hanya perubahan manual: `schema.sql`, Caddyfile, env, unit systemd |
| `SEED_PASSWORD` (isi `/etc/bookstore.env`) | login sebagai user contoh, misalnya admin `andi@toko.id` |
| Password database (isi `/etc/bookstore.env`) | hanya bila VPS di-setup ulang dari nol |

## Rollback manual

Kalau versi baru jalan (`/health` OK) tapi ternyata ada bug:

```sh
ssh deploy@<ip-vps>
cd /opt/bookstore
cp bookstore.prev bookstore.tmp && mv bookstore.tmp bookstore
sudo -n systemctl restart bookstore
```

Rollback ini tidak mengubah `main`. Deploy otomatis berikutnya memasang lagi versi bug tersebut, jadi revert commit-nya di `main` juga.

## Akses

Semua orang masuk dengan akun staf masing-masing, lewat `/auth/login`. Tidak ada akun server terpisah.

| Role | Untuk | Buku, kategori, customer, pesanan | User dan reset |
|---|---|---|---|
| `admin` | pemilik | baca dan ubah | baca dan ubah |
| `staff` | intern, daftar lewat `/auth/register` | baca dan ubah | user hanya baca (403), tombol reset tersembunyi |

Siapa pun yang bisa membuka alamat server bisa mendaftar, lalu langsung bisa mengubah dan menghapus data. Tutup pendaftaran sebelum memakai data asli.

Password tidak dicatat di repo.

Pembeli punya akun terpisah di tabel `customers`, lewat `/store/auth/login`. Akun itu tidak bisa membuka back office.

## Perintah berguna di VPS

```sh
journalctl -u bookstore -f          # log aplikasi (live)
systemctl status bookstore          # status aplikasi
journalctl -u caddy -n 50           # log Caddy
ls -lh /var/backups/bookstore       # backup harian (sudo)
```
