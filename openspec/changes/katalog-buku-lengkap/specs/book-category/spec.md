# book-category

## ADDED Requirements

### Requirement: Mengelola kategori
`/categories` SHALL menyediakan list, detail, create, update, dan delete dengan format dan pagination sesuai `api-conventions`. Kategori berisi `id`, `name`, `slug`, `created_at`, dan `updated_at`. `slug` dibuat server dari `name`.

#### Scenario: Nama sudah dipakai
- **WHEN** client membuat kategori dengan nama yang sudah ada
- **THEN** server merespons `409`

#### Scenario: Kategori masih dipakai buku
- **WHEN** client menghapus kategori yang masih punya buku
- **THEN** server merespons `409` dan kategori tidak terhapus
