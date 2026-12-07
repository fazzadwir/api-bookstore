#!/usr/bin/env bash
# Deploy versi terbaru ke VPS dengan satu perintah. Dipakai dari laptop maupun GitHub Actions
# (.github/workflows/ci.yml, setiap push ke main):
#
#   ./deploy/deploy.sh
#
# Yang dilakukan:
#   1. go vet + go test
#   2. build binary linux
#   3. upload ke VPS
#   4. simpan versi lama (bookstore.prev), pasang versi baru, restart
#   5. cek /health; kalau gagal, otomatis rollback ke versi lama
#
# Login sebagai user `deploy` (docs/deploy.md langkah 10): pemilik /opt/bookstore dan hanya boleh
# `sudo systemctl restart bookstore`, jadi tidak ada prompt password.
# Alamat VPS tidak ditulis di repo (repo public): isi DEPLOY_HOST, lihat NOTES.md "Mesin deploy baru".
#   DEPLOY_HOST=deploy@ip-vps ./deploy/deploy.sh         (ARM: tambah DEPLOY_ARCH=arm64)
set -euo pipefail

HOST="${DEPLOY_HOST:?isi DEPLOY_HOST, contoh: DEPLOY_HOST=deploy@ip-vps ./deploy/deploy.sh}"
ARCH="${DEPLOY_ARCH:-amd64}" # amd64 untuk x86_64, arm64 untuk aarch64 (cek: ssh $HOST uname -m)

cd "$(dirname "$0")/.."
trap 'rm -f bookstore' EXIT # hapus binary lokal setelah selesai

echo "==> [1/4] test"
go vet ./...
go test ./...

echo "==> [2/4] build linux/$ARCH"
CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -o bookstore .

echo "==> [3/4] upload ke $HOST"
scp -q bookstore "$HOST:~/bookstore.new"

echo "==> [4/4] pasang + restart"
# Binary yang sedang jalan tidak ditimpa langsung: salin ke .tmp lalu mv (rename atomik).
# sudo -n: gagal langsung (bukan minta password) bila izin sudo user deploy belum dipasang.
ssh "$HOST" '
set -e
cd /opt/bookstore
cp bookstore bookstore.prev
install -m 755 ~/bookstore.new bookstore.tmp
mv bookstore.tmp bookstore
sudo -n systemctl restart bookstore

for i in $(seq 1 10); do
  if curl -fsS localhost:8080/health > /dev/null 2>&1; then
    rm -f ~/bookstore.new
    echo "OK: versi baru jalan, /health sehat"
    exit 0
  fi
  sleep 1
done

echo "GAGAL: /health tidak sehat, rollback ke versi lama..."
cp bookstore.prev bookstore.tmp
mv bookstore.tmp bookstore
sudo -n systemctl restart bookstore
echo "Rollback selesai. Lihat penyebabnya: journalctl -u bookstore -n 50"
exit 1
'
