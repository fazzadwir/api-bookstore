# Deploy ke VPS (Ubuntu 24.04)

Panduan ini memasang Bookstore API di satu VPS dengan susunan berikut:

```
Internet --:80--> Caddy --127.0.0.1:8080--> bookstore (systemd) --> PostgreSQL (lokal)
```

- **Binary Go** dijalankan oleh systemd, jadi otomatis hidup lagi saat crash atau VPS reboot.
- **Caddy** menjadi pintu masuk dari internet. Saat ini masih HTTP; HTTPS aktif otomatis setelah ada domain.
- **PostgreSQL** hanya bisa diakses dari dalam VPS.

Konvensi di dokumen ini:
- `<ip>` = IP publik VPS.
- `<user>` = nama user Linux kamu sendiri di VPS, misalnya `fazza`.
- Perintah berawalan `laptop$` dijalankan di laptop, `vps$` dijalankan di VPS.

---

## 0. Cek arsitektur VPS

```sh
laptop$ ssh root@<ip> uname -m
```

| Output | Dipakai saat build |
|---|---|
| `x86_64` | `GOARCH=amd64` |
| `aarch64` | `GOARCH=arm64` |

Catat hasilnya untuk langkah 6.

---

## 1. User non-root dan SSH key

Login sebagai `root` hanya untuk langkah ini. Setelahnya selalu pakai user sendiri.

Di laptop, buat SSH key bila belum punya:

```sh
laptop$ ls ~/.ssh/id_ed25519.pub || ssh-keygen -t ed25519
```

Di VPS (sebagai root), buat user dan salin key:

```sh
vps$ adduser <user>
vps$ usermod -aG sudo <user>
vps$ rsync --archive --chown=<user>:<user> ~/.ssh /home/<user>
```

Bila `/root/.ssh/authorized_keys` belum berisi key kamu, jalankan dari laptop:
`ssh-copy-id <user>@<ip>`

**Uji dulu sebelum lanjut.** Buka terminal baru di laptop, lalu jalankan:

```sh
laptop$ ssh <user>@<ip>
vps$ sudo whoami      # harus mencetak: root
```

---

## 2. Matikan login password dan login root

> **Penting:** lakukan langkah ini hanya setelah login dengan key di langkah 1 terbukti berhasil. Kalau tidak, kamu bisa terkunci dari VPS dan harus memakai console dari provider.

```sh
vps$ sudo tee /etc/ssh/sshd_config.d/00-hardening.conf <<'EOF'
PasswordAuthentication no
PermitRootLogin no
EOF
vps$ sudo sshd -t && sudo systemctl restart ssh
```

Nama file diawali `00-` supaya dibaca sebelum file bawaan cloud-init yang mungkin mengizinkan password.

Jangan tutup sesi yang sedang aktif. Uji dulu `ssh <user>@<ip>` dari terminal baru.

---

## 3. Firewall

Urutan ini penting: izinkan SSH **sebelum** mengaktifkan firewall.

```sh
vps$ sudo ufw allow OpenSSH
vps$ sudo ufw allow 80/tcp
vps$ sudo ufw allow 443/tcp
vps$ sudo ufw enable
vps$ sudo ufw status
```

Port `8080` (API) dan `5432` (Postgres) sengaja tidak dibuka.

---

## 4. PostgreSQL

```sh
vps$ sudo apt update && sudo apt install -y postgresql
```

Buat role dan database. Ganti `PASSWORD_DB` dengan password acak yang panjang, misalnya hasil `openssl rand -hex 24`:

```sh
vps$ sudo -u postgres psql -c "CREATE ROLE bookstore LOGIN PASSWORD 'PASSWORD_DB'"
vps$ sudo -u postgres createdb -O bookstore bookstore
```

Postgres di Ubuntu secara default hanya mendengarkan `localhost`. Pastikan:

```sh
vps$ sudo ss -tlnp | grep 5432     # harus 127.0.0.1:5432, bukan 0.0.0.0:5432
```

---

## 5. Caddy

Pakai repo resmi Caddy, karena versi di repo bawaan Ubuntu tertinggal jauh.

```sh
vps$ sudo apt install -y debian-keyring debian-archive-keyring apt-transport-https curl
vps$ curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
vps$ curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
vps$ sudo chmod o+r /usr/share/keyrings/caddy-stable-archive-keyring.gpg /etc/apt/sources.list.d/caddy-stable.list
vps$ sudo apt update && sudo apt install -y caddy
```

Caddyfile dipasang di langkah 7.

---

## 6. Build dan kirim aplikasi (deploy pertama)

Di laptop, dari root repo. Sesuaikan `GOARCH` dengan hasil langkah 0:

```sh
laptop$ CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bookstore .
laptop$ scp bookstore schema.sql seed.sql deploy/bookstore.service deploy/Caddyfile deploy/backup.sh <user>@<ip>:~
```

`CGO_ENABLED=0` menghasilkan binary statis, jadi VPS tidak perlu Go terinstal.

Di VPS:

```sh
# system user khusus aplikasi: tidak bisa login, tidak punya home
vps$ sudo useradd --system --no-create-home --shell /usr/sbin/nologin bookstore
vps$ sudo mkdir -p /opt/bookstore
vps$ sudo install -m 755 ~/bookstore /opt/bookstore/bookstore

# file rahasia: hanya root yang bisa membaca (systemd membacanya sebagai root)
# buat kunci token login: openssl rand -hex 32, lalu isikan ke JWT_SECRET
# buat password untuk user contoh: openssl rand -hex 12, lalu isikan ke SEED_PASSWORD.
# Password contoh di seed.sql tertulis di repo public, jadi SEED_PASSWORD wajib diisi di server.
vps$ sudo tee /etc/bookstore.env > /dev/null <<'EOF'
DATABASE_URL=postgres://bookstore:PASSWORD_DB@127.0.0.1:5432/bookstore
ADDR=127.0.0.1:8080
ALLOW_RESET=true
JWT_SECRET=HASIL_OPENSSL_RAND
SEED_PASSWORD=PASSWORD_USER_CONTOH
EOF
vps$ sudo chmod 600 /etc/bookstore.env

# buat tabel, lalu isi data contoh (termasuk admin pertama, andi@toko.id)
vps$ psql "postgres://bookstore:PASSWORD_DB@127.0.0.1:5432/bookstore" -f ~/schema.sql -f ~/seed.sql
```

Pasang service:

```sh
vps$ sudo cp ~/bookstore.service /etc/systemd/system/
vps$ sudo systemd-analyze verify /etc/systemd/system/bookstore.service
vps$ sudo systemctl daemon-reload
vps$ sudo systemctl enable --now bookstore
vps$ systemctl status bookstore
vps$ curl localhost:8080/health          # {"status":"ok"}
```

Melihat log aplikasi:

```sh
vps$ journalctl -u bookstore -f
```

---

## 7. Pasang Caddyfile

Caddy hanya meneruskan request. Yang menolak request tanpa login adalah API sendiri, jadi pastikan dulu versi API yang jalan memang menolaknya:

```sh
vps$ curl -s -o /dev/null -w '%{http_code}\n' localhost:8080/books     # harus 401
```

Kalau hasilnya 200, jangan lanjut: tanpa penolakan itu, siapa pun bisa mengubah data. Kalau sudah 401:

```sh
vps$ caddy validate --config ~/Caddyfile --adapter caddyfile
vps$ sudo cp /etc/caddy/Caddyfile /etc/caddy/Caddyfile.prev
vps$ sudo cp ~/Caddyfile /etc/caddy/Caddyfile
vps$ sudo systemctl reload caddy
```

Uji dari laptop:

```sh
laptop$ curl http://<ip>/health                       # 200
laptop$ curl http://<ip>/store/books                  # 200, etalase untuk pembeli
laptop$ curl -i http://<ip>/books                     # 401, harus login
laptop$ curl -i http://<ip>/auth/login -d '{"email":"andi@toko.id","password":"rahasia123"}'   # 401, password contoh tidak berlaku
```

> **Keamanan:** selama belum ada domain, koneksi masih HTTP. Password dan token dikirim tanpa enkripsi. Pakai hanya untuk data latihan.

---

## 8. Backup harian

```sh
vps$ sudo install -m 755 ~/backup.sh /usr/local/bin/bookstore-backup
vps$ sudo mkdir -p /var/backups/bookstore
vps$ sudo chown postgres:postgres /var/backups/bookstore
vps$ sudo chmod 700 /var/backups/bookstore
vps$ echo '0 2 * * * postgres /usr/local/bin/bookstore-backup' | sudo tee /etc/cron.d/bookstore-backup

# uji sekali secara manual
vps$ sudo -u postgres /usr/local/bin/bookstore-backup
vps$ ls -lh /var/backups/bookstore
```

Backup berjalan setiap pukul 02:00 dan menyimpan sekitar 7 hari terakhir. Backup ini masih berada di disk yang sama dengan database. Bila datanya sudah penting, salin juga ke luar VPS:

```sh
# di VPS: salin ke home dengan pemilik kamu sendiri (folder backup hanya bisa dibaca postgres)
vps$ sudo sh -c 'install -o <user> -m 600 /var/backups/bookstore/*.sql.gz /home/<user>/'

# di laptop: kutip wajib, supaya zsh tidak memproses * secara lokal
laptop$ mkdir -p backups
laptop$ scp '<user>@<ip>:~/*.sql.gz' ./backups/
```

Folder `backups/` di laptop berisi data asli. Jangan di-commit; folder ini sudah ada di `.gitignore`.

---

## 9. Verifikasi dari luar

Dari laptop:

```sh
laptop$ curl http://<ip>/health
laptop$ nc -zv -w 3 <ip> 8080      # harus gagal (port tertutup)
laptop$ nc -zv -w 3 <ip> 5432      # harus gagal (port tertutup)
```

Smoke test CRUD (`SEED_PASSWORD` dari langkah 6):

```sh
laptop$ TOKEN=$(curl -s http://<ip>/auth/login -d '{"email":"andi@toko.id","password":"SEED_PASSWORD"}' | jq -r .token)
laptop$ AUTH="Authorization: Bearer $TOKEN"
laptop$ curl -H "$AUTH" -X POST http://<ip>/books -d '{"title":"Tes","author":"A","price":1000,"stock":1}'    # catat id-nya
laptop$ curl -H "$AUTH" "http://<ip>/books?q=Tes"
laptop$ curl -H "$AUTH" -X PUT http://<ip>/books/<id> -d '{"title":"Tes","author":"A","price":2000,"stock":5}'
laptop$ curl -H "$AUTH" -i -X DELETE http://<ip>/books/<id>
```

Ulangi pola yang sama untuk `/customers` dan `/users` (contoh body ada di README).

---

## 10. User deploy untuk CI/CD

Deploy (dari GitHub Actions maupun dari laptop) login sebagai user `deploy`, bukan user pribadi. User ini:

- login hanya dengan SSH key (tidak punya password),
- memiliki `/opt/bookstore` dan `/opt/slicing-bookstore`, jadi bisa memasang binary dan UI tanpa sudo,
- hanya boleh menjalankan satu perintah sudo: `systemctl restart bookstore`.

Binary API tetap dijalankan systemd sebagai user `bookstore`, bukan sebagai `deploy` atau root.

### a. Buat key khusus CI (di laptop)

Key ini hanya untuk GitHub Actions. Private key-nya nanti disimpan di GitHub secret, lalu dihapus dari laptop.

```sh
laptop$ KEYDIR=$(mktemp -d)
laptop$ ssh-keygen -t ed25519 -N '' -C github-actions -f "$KEYDIR/id_ed25519"

# authorized_keys user deploy = key CI + key laptop kamu sendiri (untuk deploy manual)
laptop$ cat "$KEYDIR/id_ed25519.pub" ~/.ssh/id_ed25519.pub > "$KEYDIR/authorized_keys"
laptop$ scp "$KEYDIR/authorized_keys" <user>@<ip>:~/deploy_authorized_keys
```

Jangan tutup terminal ini: `$KEYDIR` dipakai lagi di langkah c.

### b. Buat user deploy (di VPS)

```sh
laptop$ ssh <user>@<ip>

vps$ sudo adduser --disabled-password --gecos '' deploy
vps$ sudo install -d -m 700 -o deploy -g deploy /home/deploy/.ssh
vps$ sudo install -m 600 -o deploy -g deploy ~/deploy_authorized_keys /home/deploy/.ssh/authorized_keys
vps$ rm ~/deploy_authorized_keys

# folder aplikasi jadi milik deploy (folder UI dibuat dulu bila belum ada)
vps$ sudo mkdir -p /opt/slicing-bookstore
vps$ sudo chown -R deploy:deploy /opt/bookstore /opt/slicing-bookstore
```

Izin sudo terbatas. Selalu edit lewat `visudo`: file sudoers yang salah tulis bisa mematikan `sudo` untuk semua user.

```sh
vps$ sudo visudo -f /etc/sudoers.d/deploy
```

Isi file dengan satu baris ini, simpan, keluar:

```
deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart bookstore
```

```sh
vps$ sudo visudo -c                      # semua file harus "parsed OK"
vps$ ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub   # catat fingerprint untuk langkah c
```

Uji dari laptop:

```sh
laptop$ ssh deploy@<ip> 'sudo -n systemctl restart bookstore && sleep 2 && curl -fsS localhost:8080/health'   # {"status":"ok"}
laptop$ ssh deploy@<ip> 'sudo -n whoami'         # harus DITOLAK ("a password is required")
laptop$ ssh deploy@<ip> 'touch /opt/bookstore/x /opt/slicing-bookstore/x && rm /opt/bookstore/x /opt/slicing-bookstore/x'   # tanpa error
```

### c. Secret di GitHub (di laptop)

```sh
laptop$ ssh-keyscan -t ed25519 <ip> > "$KEYDIR/known_hosts"
laptop$ ssh-keygen -lf "$KEYDIR/known_hosts"     # fingerprint HARUS sama dengan hasil di VPS (langkah b)

laptop$ for repo in fazzadwir/api-bookstore fazzadwir/slicing-bookstore; do
  gh secret set DEPLOY_SSH_KEY     -R "$repo" < "$KEYDIR/id_ed25519"
  gh secret set DEPLOY_KNOWN_HOSTS -R "$repo" < "$KEYDIR/known_hosts"
  gh secret set DEPLOY_HOST        -R "$repo" --body "deploy@<ip>"
done
laptop$ gh secret list -R fazzadwir/api-bookstore      # tiga nama secret
laptop$ gh secret list -R fazzadwir/slicing-bookstore  # tiga nama secret

laptop$ rm -rf "$KEYDIR"                         # private key CI hanya tersisa di GitHub
```

### Cabut atau ganti key

- **Mesin laptop tidak dipakai lagi:** hapus barisnya dari `/home/deploy/.ssh/authorized_keys` (`sudo nano`).
- **Key CI bocor atau rutin diganti:** hapus baris berakhiran `github-actions` dari file yang sama, lalu ulangi langkah a (tanpa `cat ~/.ssh/...`, cukup tambahkan baris key baru dengan `sudo tee -a`) dan langkah c. Deploy otomatis gagal sampai secret baru terpasang.
- **Matikan akses deploy sepenuhnya:** `sudo usermod --expiredate 1 deploy`.

---

## Update aplikasi (deploy berikutnya)

Normalnya otomatis: setiap push ke `main` yang lolos test di-deploy oleh GitHub Actions (lihat "Pipeline" di bawah). Deploy manual dari laptop, di root repo:

```sh
laptop$ ./deploy/deploy.sh
```

Script ini menjalankan test, build, upload, menyimpan versi lama sebagai `bookstore.prev`, memasang versi baru, restart, lalu cek `/health`. Kalau `/health` gagal, script otomatis rollback ke versi lama. Script login sebagai `deploy@<ip>` (langkah 10), jadi tidak ada prompt password.

VPS lain atau ARM: `DEPLOY_HOST=user@ip DEPLOY_ARCH=arm64 ./deploy/deploy.sh`.

Bila `schema.sql` berubah, jalankan lagi perintah `psql ... -f schema.sql` dari langkah 6 sebelum deploy. Perintah ini aman diulang: tabel dan kolom baru ditambahkan, dan data yang ada tidak dihapus.

Cover buku hasil upload disimpan di `/var/lib/bookstore/covers`. Folder itu dibuat systemd lewat `StateDirectory` di `bookstore.service`, dan ikut dibackup oleh `backup.sh`. Setelah mengubah `bookstore.service`, jalankan `sudo systemctl daemon-reload` lalu restart.

### Pipeline

Deploy otomatis memakai `.github/workflows/ci.yml`: setiap PR dan push ke `main` menjalankan `go vet` dan semua test (dengan Postgres 16 sementara). Push ke `main` yang lolos lalu menjalankan `./deploy/deploy.sh` dengan secret `DEPLOY_SSH_KEY`, `DEPLOY_HOST`, dan `DEPLOY_KNOWN_HOSTS` (langkah 10). Log ada di tab Actions. Untuk mematikan deploy otomatis: `gh workflow disable ci -R fazzadwir/api-bookstore`.

Pipeline tidak memasang `schema.sql`: pasang skema di VPS (lihat di atas) sebelum merge ke `main`.

## Rollback manual

Bila versi baru jalan tapi ternyata salah, misalnya ada bug yang tidak tertangkap `/health`:

```sh
laptop$ ssh deploy@<ip>
vps$ cd /opt/bookstore
vps$ cp bookstore.prev bookstore.tmp && mv bookstore.tmp bookstore
vps$ sudo -n systemctl restart bookstore
vps$ curl localhost:8080/health
```

Revert juga commit-nya di `main`; kalau tidak, deploy otomatis berikutnya memasang lagi versi itu.

Binary yang sedang berjalan tidak ditimpa langsung, karena bisa gagal dengan `Text file busy`. Salin ke `.tmp` dulu, lalu `mv`.

## Setelah punya domain

1. Arahkan DNS record `A` domain ke `<ip>`.
2. Di `/etc/caddy/Caddyfile`, ganti `:80` dengan nama domain, misalnya `api.tokobuku.id`.
3. `sudo systemctl reload caddy`. Caddy otomatis mengambil sertifikat HTTPS dan mengalihkan HTTP ke HTTPS.

## Troubleshooting

| Gejala | Cek |
|---|---|
| `systemctl status bookstore` gagal | `journalctl -u bookstore -n 50`, biasanya `DATABASE_URL` salah |
| `/health` merespons 503 | `systemctl status postgresql`, password di `/etc/bookstore.env` |
| Dari luar tidak bisa diakses | `sudo ufw status`, `systemctl status caddy`, `journalctl -u caddy -n 50` |
| 502 dari Caddy | Aplikasi mati atau `ADDR` tidak sama dengan `127.0.0.1:8080` |
