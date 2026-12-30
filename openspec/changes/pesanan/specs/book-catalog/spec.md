# book-catalog

## ADDED Requirements

### Requirement: Buku yang pernah dipesan
`DELETE /books/{id}` SHALL merespons `409` bila buku itu ada di pesanan. Buku bisa disembunyikan dari toko dengan `status = "draft"`.
