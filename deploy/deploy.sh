#!/usr/bin/env bash
# Deploy versi terbaru ke VPS dengan satu perintah (jalankan dari laptop):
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
# Prasyarat: setup awal di docs/deploy.md sudah selesai (langkah 0-9).
# Ganti tujuan tanpa mengedit file: DEPLOY_HOST=user@ip DEPLOY_ARCH=arm64 ./deploy/deploy.sh
set -euo pipefail

HOST="${DEPLOY_HOST:-fazza@<ip-vps>}"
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

echo "==> [4/4] pasang + restart (mungkin diminta password sudo)"
# Binary yang sedang jalan tidak ditimpa langsung: salin ke .tmp lalu mv (rename atomik).
ssh -t "$HOST" '
set -e
cd /opt/bookstore
sudo cp bookstore bookstore.prev
sudo install -m 755 ~/bookstore.new bookstore.tmp
sudo mv bookstore.tmp bookstore
sudo systemctl restart bookstore

for i in $(seq 1 10); do
  if curl -fsS localhost:8080/health > /dev/null 2>&1; then
    rm -f ~/bookstore.new
    echo "OK: versi baru jalan, /health sehat"
    exit 0
  fi
  sleep 1
done

echo "GAGAL: /health tidak sehat, rollback ke versi lama..."
sudo cp bookstore.prev bookstore.tmp
sudo mv bookstore.tmp bookstore
sudo systemctl restart bookstore
echo "Rollback selesai. Lihat penyebabnya: journalctl -u bookstore -n 50"
exit 1
'
