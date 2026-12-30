# staff-access

## MODIFIED Requirements

### Requirement: Login wajib
Sistem SHALL membalas `401` untuk setiap request tanpa token yang sah, kecuali ke `/health`, `/docs`, `/swagger/`, `/covers/`, `/store/books`, `/store/categories`, serta endpoint daftar dan login milik staf dan pembeli. Endpoint baru SHALL terkunci sampai sengaja dibuka.

#### Scenario: Tanpa token
- **WHEN** client memanggil `GET /books` atau `GET /store/me` tanpa token
- **THEN** server merespons `401`

#### Scenario: Staff mengubah data toko
- **WHEN** token milik `staff` dipakai untuk menambah, mengubah, atau menghapus buku, cover, kategori, customer, atau status pesanan
- **THEN** server memprosesnya, sama seperti token milik `admin`

#### Scenario: Staff mengelola user
- **WHEN** token milik `staff` dipakai untuk `POST`, `PUT`, atau `DELETE` ke `/users`
- **THEN** server merespons `403`, dan tidak ada user yang berubah
