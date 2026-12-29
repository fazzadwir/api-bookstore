# orders

## ADDED Requirements

### Requirement: Memesan
`POST /store/orders` SHALL mengurangi stok dan menyimpan pesanan dalam satu transaksi, lalu merespons `201` dengan status `menunggu_pembayaran`. Harga SHALL diambil dari database. Nama, telepon, dan alamat yang tidak dikirim SHALL diambil dari profil.

#### Scenario: Satu buku stoknya kurang
- **WHEN** salah satu buku di pesanan stoknya kurang, berstatus draft, atau tidak ada
- **THEN** server merespons `409` dan stok semua buku tidak berubah

#### Scenario: Stok terakhir
- **WHEN** dua pembeli memesan satu buku terakhir bersamaan
- **THEN** satu mendapat `201`, yang lain mendapat `409`, dan stoknya `0`

#### Scenario: Harga berubah
- **WHEN** `total` yang dikirim berbeda dari hitungan server
- **THEN** server merespons `409` dan pesanan tidak dibuat

### Requirement: Batas pesanan yang belum dibayar
Pembeli yang sudah punya 5 pesanan berstatus `menunggu_pembayaran` SHALL mendapat `409` saat memesan lagi.

### Requirement: Isi pesanan tidak berubah
Perubahan judul, harga, atau profil setelah memesan SHALL tidak mengubah pesanan yang sudah ada.

### Requirement: Pesanan sendiri
Pembeli SHALL hanya bisa melihat dan membatalkan pesanannya sendiri. Pesanan orang lain SHALL dibalas `404`.

### Requirement: Urutan status
Admin SHALL hanya bisa mengubah `menunggu_pembayaran` ke `diproses`, `diproses` ke `dikirim`, dan `dikirim` ke `selesai`. `dibatalkan` hanya boleh dari `menunggu_pembayaran` atau `diproses`. Pembeli hanya bisa membatalkan dari `menunggu_pembayaran`. Perubahan lain SHALL dibalas `409`.

#### Scenario: Dibatalkan
- **WHEN** pesanan dibatalkan, walaupun tombolnya ditekan dua kali
- **THEN** stoknya kembali tepat satu kali
