# book-cover

## ADDED Requirements

### Requirement: Mengunggah cover
`PUT /books/{id}/cover` SHALL menerima gambar JPEG atau PNG maksimal 2 MB sebagai body, menyimpannya, lalu merespons `200` dengan data buku berisi `cover_url`. Cover lama SHALL diganti.

#### Scenario: Upload berhasil
- **WHEN** admin mengirim file JPEG 300 KB ke `PUT /books/1/cover`
- **THEN** server merespons `200`, dan alamat di `cover_url` menampilkan gambar itu

#### Scenario: Bukan gambar
- **WHEN** admin mengirim file teks dengan `Content-Type: image/png`
- **THEN** server merespons `415` dan cover lama tidak berubah

#### Scenario: Terlalu besar
- **WHEN** admin mengirim file lebih dari 2 MB
- **THEN** server merespons `413`

#### Scenario: Staff mengunggah
- **WHEN** token milik staff dipakai untuk mengunggah
- **THEN** cover tersimpan, sama seperti bila admin yang mengunggah

### Requirement: Menampilkan cover
`GET /covers/{file}` SHALL membalas gambar tanpa login. Alamat yang bukan nama file cover SHALL dibalas `404`, termasuk yang mencoba keluar dari folder cover.

### Requirement: Menghapus cover
`DELETE /books/{id}/cover` SHALL menghapus cover dan merespons `204`. Buku tanpa cover SHALL memiliki `cover_url` bernilai `null`.
