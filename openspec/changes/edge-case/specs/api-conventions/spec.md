# api-conventions

## ADDED Requirements

### Requirement: Isian yang tidak wajar
Isian dari client SHALL tidak pernah menyebabkan `500`. Isian yang tidak bisa disimpan SHALL dibalas `400`, kecuali karakter NUL, yang SHALL dibuang dari teks.

#### Scenario: Angka di luar batas
- **WHEN** client mengirim `price` atau `stock` di atas 1.000.000.000, atau `page` di atas 1.000.000
- **THEN** server merespons `400`

#### Scenario: JSON yang tidak utuh
- **WHEN** ada teks lain setelah JSON
- **THEN** server merespons `400` dan tidak ada yang disimpan

### Requirement: Token setelah reset
`POST /reset` SHALL membuat semua token yang dibuat sebelumnya tidak berlaku.
