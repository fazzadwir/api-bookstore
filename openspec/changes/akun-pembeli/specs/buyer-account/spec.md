# buyer-account

## ADDED Requirements

### Requirement: Mendaftar sebagai pembeli
`POST /store/auth/register` SHALL membuat akun pembeli yang langsung aktif, lalu merespons `201` dengan token dan profilnya. Email SHALL disimpan dengan huruf kecil. Password SHALL disimpan sebagai hash bcrypt dan tidak pernah muncul di respons mana pun.

#### Scenario: Email sudah dicatat staf
- **WHEN** pembeli mendaftar dengan email yang sudah ada di data customer, dengan huruf besar kecil apa pun
- **THEN** server merespons `409` dan data customer itu tidak berubah

#### Scenario: Terlalu banyak pendaftaran
- **WHEN** sudah ada 100 akun yang dibuat dalam satu jam terakhir
- **THEN** server merespons `429`

### Requirement: Login pembeli
`POST /store/auth/login` SHALL membalas token yang berlaku 8 jam. Email yang tidak punya akun dan password yang salah SHALL dibalas `401` dengan pesan yang sama. Lima kegagalan dalam 15 menit untuk satu email SHALL dibalas `429`.

#### Scenario: Customer tanpa akun
- **WHEN** seseorang login dengan email customer yang dicatat staf
- **THEN** server merespons `401`

### Requirement: Token staf dan token pembeli terpisah
Token pembeli SHALL ditolak dengan `401` di semua endpoint back office, dan token staf SHALL ditolak dengan `401` di endpoint pembeli, walaupun id pemiliknya sama.

#### Scenario: Id yang sama
- **WHEN** token pembeli dengan id 1 dipakai untuk `GET /users`, atau token staf dengan id 1 dipakai untuk `GET /store/me`
- **THEN** server merespons `401`

### Requirement: Profil sendiri
`GET /store/me` dan `PUT /store/me` SHALL hanya membaca dan mengubah data pemilik token. Yang bisa diubah hanya `name`, `phone`, dan `address`.

#### Scenario: Email ikut dikirim
- **WHEN** pembeli mengirim `PUT /store/me` dengan field `email`
- **THEN** server merespons `200` dan email tidak berubah

### Requirement: Mengganti password
`PUT /store/me/password` SHALL meminta password yang sekarang, membatalkan semua token lama, lalu membalas token baru.

#### Scenario: Password sekarang salah
- **WHEN** `current_password` tidak cocok
- **THEN** server merespons `403`, dan kegagalannya dihitung bersama login yang gagal

### Requirement: Token berhenti berlaku
Token pembeli SHALL tidak berlaku setelah logout, ganti password, akunnya dihapus staf, atau database direset.
