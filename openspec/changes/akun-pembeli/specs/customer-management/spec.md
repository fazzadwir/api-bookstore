# customer-management

## MODIFIED Requirements

### Requirement: Representasi customer
Customer SHALL direpresentasikan sebagai `{"id", "name", "email", "phone", "address", "has_account", "created_at", "updated_at"}`. `email`, `phone`, dan `address` boleh berupa string kosong. `has_account` bernilai `true` bila pembeli itu mendaftar sendiri. Hash password SHALL tidak pernah ditampilkan.

#### Scenario: Customer tanpa kontak lengkap
- **WHEN** client mengirim `POST /customers` dengan `{"name": "Siti"}` saja
- **THEN** server merespons `201`, `email`, `phone`, `address` bernilai `""`, dan `has_account` bernilai `false`

## ADDED Requirements

### Requirement: Email customer yang punya akun
`PUT /customers/{id}` SHALL merespons `400` bila email customer yang punya akun dikosongkan, dan `409` bila email itu sudah dipakai akun lain. Customer tanpa akun tetap boleh tanpa email atau memakai email yang sama.

#### Scenario: Email dikosongkan
- **WHEN** staf mengosongkan email customer yang punya akun
- **THEN** server merespons `400` dan pembeli itu tetap bisa login
