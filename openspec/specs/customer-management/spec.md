# customer-management Specification

## Purpose

Mengelola data pembeli toko (customers). Customer tidak login; datanya dipakai staf, dan di tahap 3 menjadi pemilik pesanan.

## Requirements

### Requirement: Representasi customer
Customer SHALL direpresentasikan sebagai `{"id", "name", "email", "phone", "address", "created_at", "updated_at"}`. `email`, `phone`, dan `address` boleh berupa string kosong.

#### Scenario: Customer tanpa kontak lengkap
- **WHEN** client mengirim `POST /customers` dengan `{"name": "Siti"}` saja
- **THEN** server merespons `201` dan `email`, `phone`, `address` bernilai `""`

### Requirement: Membuat customer
`POST /customers` SHALL membuat customer dari `name`, `email`, `phone`, dan `address`, lalu merespons `201` dengan data customer baru.

#### Scenario: Create berhasil
- **WHEN** client mengirim `POST /customers` dengan `{"name": "Siti", "email": "siti@mail.com", "phone": "08123456789", "address": "Bandung"}`
- **THEN** server merespons `201` dengan data customer berisi `id` baru

### Requirement: Validasi data customer
Sistem SHALL merespons `400` bila `name` kosong, atau `email` diisi tetapi tidak mengandung `@`. Email customer tidak wajib unik.

#### Scenario: Nama kosong
- **WHEN** client mengirim `POST /customers` dengan `name = ""`
- **THEN** server merespons `400`

#### Scenario: Email tidak valid
- **WHEN** client mengirim `POST /customers` dengan `email = "siti"`
- **THEN** server merespons `400`

### Requirement: Melihat customer
`GET /customers` SHALL mengembalikan daftar customer dengan pagination sesuai `api-conventions`, dan `GET /customers/{id}` SHALL mengembalikan satu customer atau `404` bila tidak ada.

#### Scenario: Customer tidak ada
- **WHEN** client memanggil `GET /customers/99999`
- **THEN** server merespons `404`

### Requirement: Mengubah customer
`PUT /customers/{id}` SHALL mengganti `name`, `email`, `phone`, dan `address` dengan aturan validasi yang sama seperti create, memperbarui `updated_at`, lalu merespons `200`, atau `404` bila customer tidak ada.

#### Scenario: Update alamat
- **WHEN** client mengirim `PUT /customers/1` dengan `address = "Jakarta"` dan `name` valid
- **THEN** server merespons `200` dan `GET /customers/1` mengembalikan `address = "Jakarta"`

### Requirement: Menghapus customer
`DELETE /customers/{id}` SHALL menghapus customer secara permanen dan merespons `204` tanpa body, atau `404` bila customer tidak ada.

#### Scenario: Delete berhasil
- **WHEN** client memanggil `DELETE /customers/1`
- **THEN** server merespons `204`
