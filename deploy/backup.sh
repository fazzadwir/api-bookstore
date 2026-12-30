#!/usr/bin/env bash
# Backup harian database dan cover buku. Menyimpan 7 hari terakhir.
#
# Pasang (sebagai root):
#   cp deploy/backup.sh /usr/local/bin/bookstore-backup && chmod 755 /usr/local/bin/bookstore-backup
#   mkdir -p /var/backups/bookstore && chown postgres:postgres /var/backups/bookstore
#   echo '0 2 * * * postgres /usr/local/bin/bookstore-backup' > /etc/cron.d/bookstore-backup
#
# Restore:
#   gunzip -c /var/backups/bookstore/bookstore-<tanggal>.sql.gz | sudo -u postgres psql bookstore
#   sudo tar -xzf /var/backups/bookstore/covers-<tanggal>.tar.gz -C /var/lib/bookstore
#   sudo chown -R bookstore:bookstore /var/lib/bookstore/covers
set -euo pipefail
umask 077 # file backup hanya bisa dibaca pemiliknya (postgres), karena berisi seluruh isi database

DIR=/var/backups/bookstore
FILE="$DIR/bookstore-$(date +%F).sql.gz"

pg_dump bookstore | gzip > "$FILE.tmp"
mv "$FILE.tmp" "$FILE"
find "$DIR" -name 'bookstore-*.sql.gz' -mtime +7 -delete

COVERS=/var/lib/bookstore/covers
if [[ -d $COVERS ]]; then
  CFILE="$DIR/covers-$(date +%F).tar.gz"
  tar -czf "$CFILE.tmp" -C "$(dirname "$COVERS")" covers
  mv "$CFILE.tmp" "$CFILE"
  find "$DIR" -name 'covers-*.tar.gz' -mtime +7 -delete
fi

echo "backup selesai: $FILE"
