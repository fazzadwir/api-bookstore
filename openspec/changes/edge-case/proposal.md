# Proposal

## Why

Semua endpoint diuji dengan isian di luar kebiasaan. Beberapa di antaranya dibalas `500`, atau disimpan dengan nilai yang salah.

## What Changes

- Karakter NUL dibuang dari semua isian teks, dan email maksimal 254 karakter.
- Harga dan stok maksimal 1.000.000.000, supaya total pesanan tidak meluap.
- `page` maksimal 1.000.000.
- Teks lain setelah JSON dibalas `400`.
- Gambar yang terpotong tidak bisa menjadi cover (`415`).
- Reset tidak bertabrakan dengan pesanan yang sedang disimpan, dan semua token lama hangus.
- Admin terakhir tidak bisa dihapus atau dijadikan staff (`409`).
- Nama maksimal 100 karakter, judul, penulis, dan penerbit 200, telepon 25, dan alamat 500.
- `stock` yang tidak dikirim di `PUT /books/{id}` tidak berubah.
- Setiap balasan di test dicocokkan dengan `openapi.json`.

## Capabilities

### Modified Capabilities

- `api-conventions`: batas isian dan reset.

## Impact

- Tidak ada perubahan database dan bentuk response. Yang berubah hanya balasan untuk isian yang salah.
- UI lama yang selalu mengirim `stock` saat mengedit buku tetap jalan, tetapi masih bisa menimpa stok. UI baru mengirimnya hanya kalau diubah.
