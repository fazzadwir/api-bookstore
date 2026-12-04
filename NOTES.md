# Catatan: alur kerja dan deploy

Setup awal server ada di [docs/deploy.md](docs/deploy.md). Catatan ini untuk pekerjaan sehari-hari.

## Alur perubahan

```
ubah kode di laptop  ->  cek lokal  ->  ./deploy/deploy.sh  ->  live di http://<ip-vps>
```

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

```sh
./deploy/deploy.sh
```

Yang dilakukan script ini:

1. `go vet` dan `go test`. Kalau gagal, deploy berhenti.
2. Build binary linux/amd64.
3. Upload ke VPS.
4. Simpan versi lama sebagai `bookstore.prev`, pasang versi baru, lalu restart.
5. Cek `/health`. Kalau gagal, otomatis rollback ke versi lama.

Password sudo VPS diminta sekali.

### 3. Cek hasil

```sh
curl http://<ip-vps>/health
```

Lalu buka `http://<ip-vps>/docs`.

## Yang ikut ter-deploy

Hanya isi binary:

- semua file `.go`
- `docs/index.html` (halaman docs)
- `seed.sql` (data untuk tombol reset)

## Yang TIDAK ikut ter-deploy (pasang manual di VPS)

| Kalau mengubah | Yang dilakukan |
|---|---|
| `schema.sql` (tabel atau kolom baru) | Jalankan `psql ... -f schema.sql` di VPS **sebelum** deploy. Ini hanya bisa membuat tabel baru, tidak bisa mengubah tabel yang sudah ada |
| `deploy/Caddyfile` | `scp` ke VPS, `caddy validate`, `sudo cp` ke `/etc/caddy/Caddyfile`, lalu `sudo systemctl reload caddy`. Jangan menimpa hash password dengan placeholder |
| Env (`/etc/bookstore.env`) | Edit langsung di VPS, lalu `sudo systemctl restart bookstore` |
| `deploy/bookstore.service` | `sudo cp` ke `/etc/systemd/system/`, `sudo systemctl daemon-reload`, lalu `sudo systemctl restart bookstore` |

## Deploy UI (repo slicing-bookstore)

UI admin Svelte ada di repo terpisah, `slicing-bookstore`. Caddy menyajikannya sebagai file statis di `http://<ip-vps>/app/` tanpa basic auth, supaya halaman login UI bisa tampil. Login di UI memakai akun basic auth yang sama (`admin` / `dev`); semua request data tetap dikunci basic auth di Caddy.

Sekali saja, pasang blok `/app/` di Caddyfile:

```sh
# dari laptop
scp deploy/Caddyfile fazza@<ip-vps>:~/Caddyfile.new
ssh fazza@<ip-vps>

# di VPS: salin baris hash password dari Caddyfile lama ke ~/Caddyfile.new dulu
sudo grep -A3 basic_auth /etc/caddy/Caddyfile
nano ~/Caddyfile.new
caddy validate --config ~/Caddyfile.new
sudo cp /etc/caddy/Caddyfile /etc/caddy/Caddyfile.prev
sudo cp ~/Caddyfile.new /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

Setiap update UI, dari folder `slicing-bookstore` (butuh `DEPLOY_HOST`, lihat "Mesin deploy baru"):

```sh
./deploy.sh
```

Cek: buka `http://<ip-vps>/app/`, masuk dengan akun `admin` atau `dev`, lalu pastikan daftar buku tampil. Password salah harus memunculkan pesan di halaman login, bukan pop-up browser. Login sebagai `dev` lalu buka `http://<ip-vps>/reset`: harus tetap `403`.

Rollback UI: `cd /opt/slicing-bookstore && sudo rm -rf dist && sudo mv dist.prev dist`. Rollback Caddyfile: `sudo cp /etc/caddy/Caddyfile.prev /etc/caddy/Caddyfile && sudo systemctl reload caddy`.

## Mesin deploy baru

Mesin yang hanya untuk coding cukup mengikuti README ("Setup di mesin baru"). Mesin yang juga dipakai untuk deploy butuh tiga hal tambahan.

### 1. SSH key

VPS hanya menerima login SSH memakai key (password ditolak), jadi `ssh-copy-id` tidak bisa dipakai. Daftarkan key mesin baru dari mesin yang sudah punya akses:

```sh
# di mesin baru
ls ~/.ssh/id_ed25519.pub || ssh-keygen -t ed25519
cat ~/.ssh/id_ed25519.pub            # salin satu baris ini

# di mesin lama (yang sudah bisa ssh)
echo 'ssh-ed25519 AAAA...isi-key... nama@mesin-baru' | ssh fazza@<ip-vps> 'cat >> ~/.ssh/authorized_keys'

# cek dari mesin baru
ssh fazza@<ip-vps> hostname     # harus menampilkan: web-porto
```

Bila mesin tidak dipakai lagi, hapus barisnya dari `~/.ssh/authorized_keys` di VPS.

### 2. Alamat VPS untuk deploy UI

Repo `slicing-bookstore` public, jadi alamat VPS tidak ditulis di sana. Simpan di shell:

```sh
echo 'export DEPLOY_HOST=fazza@<ip-vps>' >> ~/.zshrc
```

`./deploy/deploy.sh` di repo ini sudah memakai alamat itu sebagai default.

### 3. Secret dari password manager

Tidak ada di repo mana pun:

| Secret | Dipakai saat |
|---|---|
| Password sudo user `fazza` di VPS | setiap deploy (pasang file, restart service) |
| Password basic auth `admin` / `dev` | login `/docs` dan UI `/app/` |
| Password database (isi `/etc/bookstore.env`) | hanya bila VPS di-setup ulang dari nol |

## Rollback manual

Kalau versi baru jalan (`/health` OK) tapi ternyata ada bug:

```sh
ssh fazza@<ip-vps>
cd /opt/bookstore
sudo cp bookstore.prev bookstore.tmp && sudo mv bookstore.tmp bookstore
sudo systemctl restart bookstore
```

## Akses

| Akun | Untuk | Bisa reset data? |
|---|---|---|
| `admin` | pemilik | ya |
| `dev` | intern | tidak (403, tombol tersembunyi) |

Password tidak dicatat di repo.

## Perintah berguna di VPS

```sh
journalctl -u bookstore -f          # log aplikasi (live)
systemctl status bookstore          # status aplikasi
journalctl -u caddy -n 50           # log Caddy
ls -lh /var/backups/bookstore       # backup harian (sudo)
```
