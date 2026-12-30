# staff-access

## ADDED Requirements

### Requirement: Login wajib
Sistem SHALL membalas `401` untuk setiap request tanpa token login yang sah, kecuali ke `/health`, `/docs`, `/swagger/`, `/covers/`, `/store/`, `/auth/register`, dan `/auth/login`. Endpoint baru SHALL terkunci sampai sengaja dibuka.

#### Scenario: Tanpa token
- **WHEN** client memanggil `GET /books` tanpa token, atau dengan basic auth
- **THEN** server merespons `401`

#### Scenario: Staff mengubah data toko
- **WHEN** token milik `staff` dipakai untuk menambah, mengubah, atau menghapus buku, cover, kategori, customer, atau status pesanan
- **THEN** server memprosesnya, sama seperti token milik `admin`

#### Scenario: Staff mengelola user
- **WHEN** token milik `staff` dipakai untuk `POST`, `PUT`, atau `DELETE` ke `/users`
- **THEN** server merespons `403`, dan tidak ada user yang berubah

### Requirement: Reset hanya untuk admin
`GET /reset` dan `POST /reset` SHALL membalas `403` untuk token milik `staff`.

### Requirement: Password contoh tidak berlaku di server
Bila `SEED_PASSWORD` diisi, user yang masih memakai password dari `seed.sql` SHALL diganti password-nya saat aplikasi mulai dan setelah reset. Password yang sudah diganti pemiliknya SHALL tidak berubah.

#### Scenario: Setelah reset
- **WHEN** admin memanggil `POST /reset` di server yang mengisi `SEED_PASSWORD`
- **THEN** login dengan password dari `seed.sql` dibalas `401`

### Requirement: Batas pendaftar
`POST /auth/register` SHALL membalas `429` bila sudah ada 100 user baru dalam satu jam terakhir. User yang mendaftar SHALL langsung bisa login dengan role `staff`.
