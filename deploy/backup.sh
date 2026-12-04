#!/usr/bin/env bash
# Backup harian database bookstore. Menyimpan 7 hari terakhir.
#
# Pasang (sebagai root):
#   cp deploy/backup.sh /usr/local/bin/bookstore-backup && chmod 755 /usr/local/bin/bookstore-backup
#   mkdir -p /var/backups/bookstore && chown postgres:postgres /var/backups/bookstore
#   echo '0 2 * * * postgres /usr/local/bin/bookstore-backup' > /etc/cron.d/bookstore-backup
#
# Restore:
#   gunzip -c /var/backups/bookstore/bookstore-<tanggal>.sql.gz | sudo -u postgres psql bookstore
set -euo pipefail
umask 077 # file backup hanya bisa dibaca pemiliknya (postgres), karena berisi seluruh isi database

DIR=/var/backups/bookstore
FILE="$DIR/bookstore-$(date +%F).sql.gz"

pg_dump bookstore | gzip > "$FILE.tmp"
mv "$FILE.tmp" "$FILE"
find "$DIR" -name 'bookstore-*.sql.gz' -mtime +7 -delete

echo "backup selesai: $FILE"
