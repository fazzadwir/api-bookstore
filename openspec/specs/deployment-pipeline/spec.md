# deployment-pipeline Specification

## Purpose

Menjamin setiap perubahan kode API dan UI admin diuji otomatis, lalu dipasang ke VPS hanya bila lolos, dengan rollback bila versi baru tidak sehat dan kredensial deploy yang hak aksesnya dibatasi.

## Requirements

### Requirement: Pemeriksaan otomatis API
Setiap pull request dan setiap push ke `main` di repo API SHALL menjalankan `go vet` dan seluruh test, termasuk test yang memakai database Postgres. Hasilnya SHALL tampil sebagai status lulus atau gagal di commit atau PR tersebut.

#### Scenario: Test database ikut dijalankan
- **WHEN** PR dibuka di repo API
- **THEN** pipeline menjalankan test di `api_test.go` terhadap database Postgres kosong yang sudah berisi tabel dari `schema.sql`, bukan melewatinya (skip)

#### Scenario: Test gagal
- **WHEN** salah satu test atau `go vet` gagal
- **THEN** status pipeline di commit atau PR tersebut menjadi gagal

### Requirement: Pemeriksaan otomatis UI
Setiap pull request dan setiap push ke `main` di repo UI SHALL menginstal dependensi dari lockfile, menjalankan unit test, dan membangun UI. Hasilnya SHALL tampil sebagai status lulus atau gagal.

#### Scenario: Build UI gagal
- **WHEN** PR di repo UI berisi kode yang membuat `npm run build` gagal
- **THEN** status pipeline di PR tersebut menjadi gagal

### Requirement: Deploy otomatis hanya dari main yang lolos
Push ke `main` SHALL memicu deploy ke VPS hanya setelah semua pemeriksaan di repo itu lulus. Pull request dan push ke branch lain SHALL tidak pernah memicu deploy.

#### Scenario: Push ke main lolos
- **WHEN** commit di-push ke `main` dan semua pemeriksaan lulus
- **THEN** versi baru terpasang di VPS tanpa langkah manual

#### Scenario: Push ke main gagal test
- **WHEN** commit di-push ke `main` tetapi ada test yang gagal
- **THEN** deploy tidak dijalankan dan VPS tetap menjalankan versi sebelumnya

#### Scenario: Pull request
- **WHEN** PR dibuka atau diperbarui
- **THEN** pemeriksaan berjalan, tetapi tidak ada deploy

### Requirement: Rollback otomatis API
Setelah memasang binary API baru, deploy SHALL memeriksa `GET /health` di VPS. Bila tidak sehat dalam 10 detik, deploy SHALL memasang kembali binary sebelumnya dan berstatus gagal.

#### Scenario: Versi baru tidak sehat
- **WHEN** binary baru terpasang tetapi `/health` tidak merespons `200` dalam 10 detik
- **THEN** binary sebelumnya dipasang dan dijalankan kembali, dan job deploy berstatus gagal

#### Scenario: Versi baru sehat
- **WHEN** binary baru terpasang dan `/health` merespons `200`
- **THEN** job deploy berstatus lulus dan binary sebelumnya tetap disimpan untuk rollback manual

### Requirement: Deploy UI atomik dengan rollback
Deploy UI SHALL menukar folder UI lama dengan yang baru dalam satu langkah, sehingga pengunjung tidak pernah mendapat folder setengah jadi. Bila `/app/` tidak merespons `200` setelah ditukar, deploy SHALL mengembalikan folder sebelumnya dan berstatus gagal.

#### Scenario: UI baru tidak bisa diakses
- **WHEN** folder UI baru terpasang tetapi `GET /app/` di VPS tidak merespons `200`
- **THEN** folder UI sebelumnya dipasang kembali dan job deploy berstatus gagal

### Requirement: Deploy tidak tumpang tindih
Dalam satu repo, deploy SHALL berjalan satu per satu. Deploy yang dipicu saat deploy lain masih berjalan SHALL menunggu, bukan membatalkan deploy yang sedang berjalan.

#### Scenario: Dua push beruntun
- **WHEN** dua commit di-push ke `main` berdekatan sehingga deploy pertama belum selesai
- **THEN** deploy kedua mulai setelah deploy pertama selesai, dan VPS berakhir di versi commit kedua

### Requirement: Kredensial deploy berhak akses minimum
Pipeline SHALL login ke VPS sebagai user khusus deploy dengan SSH key khusus pipeline. User itu SHALL hanya bisa menulis folder aplikasi dan me-restart service API, tanpa sudo lain. Key dan alamat VPS SHALL disimpan sebagai secret, tidak ditulis di repo.

#### Scenario: Perintah sudo lain ditolak
- **WHEN** user deploy menjalankan perintah sudo selain me-restart service API
- **THEN** perintah ditolak

#### Scenario: Secret tidak bocor ke repo
- **WHEN** isi kedua repo diperiksa
- **THEN** tidak ada private key, password, maupun alamat VPS di file workflow

### Requirement: Identitas VPS diverifikasi
Pipeline SHALL memverifikasi host key VPS terhadap nilai yang disimpan sebagai secret sebelum mengirim file, dan SHALL gagal bila host key tidak cocok.

#### Scenario: Host key berubah
- **WHEN** host key VPS tidak sama dengan secret `known_hosts`
- **THEN** koneksi SSH ditolak dan deploy gagal tanpa mengirim file

### Requirement: Deploy manual tetap tersedia
Script deploy di masing-masing repo SHALL tetap bisa dijalankan dari laptop dengan perilaku yang sama seperti pipeline (test, pasang, cek, rollback), tanpa meminta password sudo.

#### Scenario: Deploy manual dari laptop
- **WHEN** pemilik menjalankan `./deploy/deploy.sh` dari laptop yang key-nya terdaftar di user deploy
- **THEN** versi lokal terpasang di VPS tanpa prompt password
