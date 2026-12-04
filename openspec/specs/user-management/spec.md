# user-management Specification

## Purpose

Mengelola data staf toko (users): siapa saja yang nantinya bisa login dan mengelola toko. Tahap 1 hanya CRUD data; login dan pembatasan akses menyusul di tahap 2.

## Requirements

### Requirement: Representasi user
User SHALL direpresentasikan sebagai `{"id", "name", "email", "role", "created_at", "updated_at"}`. Response MUST NOT mengandung password maupun hash password dalam bentuk apa pun.

#### Scenario: Password tidak bocor
- **WHEN** client memanggil endpoint user mana pun yang mengembalikan data user
- **THEN** body response tidak mengandung field `password` maupun `password_hash`

### Requirement: Membuat user
`POST /users` SHALL membuat user dari `name`, `email`, `password`, dan `role`, lalu merespons `201` dengan data user baru. Password MUST disimpan sebagai hash satu arah, bukan teks asli.

#### Scenario: Create berhasil
- **WHEN** client mengirim `POST /users` dengan `{"name": "Budi", "email": "budi@toko.id", "password": "rahasia123", "role": "staff"}`
- **THEN** server merespons `201` dengan data user berisi `id` baru dan `role = "staff"`

#### Scenario: Password tersimpan sebagai hash
- **WHEN** user berhasil dibuat
- **THEN** nilai yang tersimpan di database bukan teks `rahasia123`

### Requirement: Validasi data user
Sistem SHALL merespons `400` bila `name` kosong, `email` kosong atau tidak mengandung `@`, `password` kurang dari 8 karakter (saat create), atau `role` bukan `admin` atau `staff`.

#### Scenario: Role tidak dikenal
- **WHEN** client mengirim `POST /users` dengan `role = "superuser"`
- **THEN** server merespons `400`

#### Scenario: Password terlalu pendek
- **WHEN** client mengirim `POST /users` dengan `password = "123"`
- **THEN** server merespons `400`

### Requirement: Email user unik
Email user SHALL unik. Membuat atau mengubah user dengan email yang sudah dipakai user lain MUST menghasilkan `409`.

#### Scenario: Email duplikat saat create
- **GIVEN** sudah ada user dengan email `budi@toko.id`
- **WHEN** client mengirim `POST /users` dengan email `budi@toko.id`
- **THEN** server merespons `409`

### Requirement: Melihat user
`GET /users` SHALL mengembalikan daftar user dengan pagination sesuai `api-conventions`, dan `GET /users/{id}` SHALL mengembalikan satu user atau `404` bila tidak ada.

#### Scenario: Detail user
- **WHEN** client memanggil `GET /users/1` dan user 1 ada
- **THEN** server merespons `200` dengan data user tersebut

#### Scenario: User tidak ada
- **WHEN** client memanggil `GET /users/99999`
- **THEN** server merespons `404`

### Requirement: Mengubah user
`PUT /users/{id}` SHALL mengganti `name`, `email`, dan `role`, memperbarui `updated_at`, lalu merespons `200`. Field `password` bersifat opsional: bila diisi, password diganti dengan aturan yang sama seperti saat create.

#### Scenario: Update tanpa password
- **WHEN** client mengirim `PUT /users/1` dengan `name`, `email`, `role` tanpa `password`
- **THEN** server merespons `200` dan password lama tetap berlaku

#### Scenario: Update user yang tidak ada
- **WHEN** client mengirim `PUT /users/99999` dengan data valid
- **THEN** server merespons `404`

### Requirement: Menghapus user
`DELETE /users/{id}` SHALL menghapus user secara permanen dan merespons `204` tanpa body, atau `404` bila user tidak ada.

#### Scenario: Delete berhasil
- **WHEN** client memanggil `DELETE /users/1`
- **THEN** server merespons `204` dan `GET /users/1` setelahnya merespons `404`
