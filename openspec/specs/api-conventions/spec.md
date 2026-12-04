# api-conventions Specification

## Purpose

Aturan bersama yang berlaku untuk semua endpoint API toko buku: format JSON, pagination list, format error, validasi id, dan health check untuk monitoring deploy.

## Requirements

### Requirement: Response berformat JSON
Semua response API SHALL berformat JSON dengan header `Content-Type: application/json`, kecuali response `204 No Content` yang tidak memiliki body.

#### Scenario: Response sukses berupa JSON
- **WHEN** client memanggil endpoint yang berhasil dan mengembalikan data
- **THEN** response memiliki header `Content-Type: application/json` dan body JSON valid

### Requirement: Format error seragam
Setiap response error (status 4xx dan 5xx) SHALL memiliki body `{"error": "<pesan>"}`. Pesan error 5xx MUST NOT membocorkan detail internal seperti pesan error database.

#### Scenario: Error validasi
- **WHEN** client mengirim data yang tidak valid
- **THEN** server merespons `400` dengan body `{"error": "<pesan yang menjelaskan field yang salah>"}`

#### Scenario: Error internal
- **WHEN** terjadi kegagalan tak terduga di server, misalnya database mati
- **THEN** server merespons `500` dengan body `{"error": "internal server error"}`

### Requirement: Body request tidak valid
Endpoint create dan update SHALL menolak body yang bukan JSON valid dengan status `400`.

#### Scenario: JSON rusak
- **WHEN** client mengirim `POST` dengan body `{"title": ` (JSON tidak lengkap)
- **THEN** server merespons `400`

### Requirement: Pagination pada list
Endpoint list SHALL menerima query `page` (default 1) dan `limit` (default 10, maksimum 100), lalu mengembalikan `{"data": [...], "meta": {"page": n, "limit": n, "total": n}}`, dengan `total` berisi jumlah seluruh record. Data diurutkan berdasarkan `id` naik.

#### Scenario: List tanpa query
- **WHEN** client memanggil `GET /books` tanpa query
- **THEN** server merespons `200` dengan maksimal 10 item dan `meta.page = 1`, `meta.limit = 10`

#### Scenario: Halaman kedua
- **GIVEN** ada 15 buku
- **WHEN** client memanggil `GET /books?page=2&limit=10`
- **THEN** `data` berisi 5 item dan `meta.total = 15`

#### Scenario: Limit melebihi batas
- **WHEN** client memanggil `GET /books?limit=1000`
- **THEN** server memakai `limit = 100`

#### Scenario: Halaman kosong
- **WHEN** client meminta halaman di luar jumlah data
- **THEN** server merespons `200` dengan `data: []`, bukan `null`

#### Scenario: Query pagination tidak valid
- **WHEN** client memanggil `GET /books?page=abc` atau `page=0`
- **THEN** server merespons `400`

### Requirement: Validasi id pada path
Endpoint dengan `{id}` SHALL merespons `400` bila id bukan bilangan bulat positif, dan `404` bila id valid tetapi record tidak ada.

#### Scenario: Id bukan angka
- **WHEN** client memanggil `GET /books/abc`
- **THEN** server merespons `400`

#### Scenario: Record tidak ditemukan
- **WHEN** client memanggil `GET /books/99999` dan buku itu tidak ada
- **THEN** server merespons `404` dengan body `{"error": "book not found"}`

### Requirement: Health check
Sistem SHALL menyediakan `GET /health` yang merespons `200` dengan `{"status": "ok"}` bila database bisa dihubungi, dan `503` bila tidak.

#### Scenario: Sistem sehat
- **WHEN** database berjalan dan client memanggil `GET /health`
- **THEN** server merespons `200` dengan `{"status": "ok"}`

#### Scenario: Database tidak bisa dihubungi
- **WHEN** database mati dan client memanggil `GET /health`
- **THEN** server merespons `503`
