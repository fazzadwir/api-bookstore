-- Skema database toko buku.
-- Aman dijalankan berulang kali: yang sudah ada dilewati, data tidak dihapus.
-- Jalankan: psql "$DATABASE_URL" -f schema.sql

-- users = staf toko.
CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    name          TEXT        NOT NULL,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL CHECK (role IN ('admin', 'staff')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- books = katalog buku. price dalam rupiah (bilangan bulat, bukan float).
CREATE TABLE IF NOT EXISTS books (
    id         BIGSERIAL PRIMARY KEY,
    title      TEXT        NOT NULL,
    author     TEXT        NOT NULL,
    price      BIGINT      NOT NULL CHECK (price >= 0),
    stock      INTEGER     NOT NULL CHECK (stock >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- customers = pembeli, dicatat staf atau mendaftar sendiri. Kontak boleh kosong.
CREATE TABLE IF NOT EXISTS customers (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    email      TEXT        NOT NULL DEFAULT '',
    phone      TEXT        NOT NULL DEFAULT '',
    address    TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- status = pending untuk staf yang mendaftar sendiri dan belum disetujui admin.
-- Default active, supaya staf yang sudah ada tetap aktif.
ALTER TABLE users ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active'
    CHECK (status IN ('pending', 'active'));

-- token_version = angka yang ikut ditulis di token login. Logout dan ganti password menaikkannya,
-- jadi semua token lama user itu langsung tidak berlaku.
ALTER TABLE users ADD COLUMN IF NOT EXISTS token_version INTEGER NOT NULL DEFAULT 0;

-- categories = kategori buku. slug = nama versi URL ("Fiksi Sejarah" menjadi "fiksi-sejarah").
CREATE TABLE IF NOT EXISTS categories (
    id         BIGSERIAL PRIMARY KEY,
    name       TEXT        NOT NULL,
    slug       TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Data buku yang lebih lengkap. Semuanya punya nilai awal, supaya buku yang sudah ada tetap sah.
ALTER TABLE books ADD COLUMN IF NOT EXISTS isbn           TEXT    NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN IF NOT EXISTS publisher      TEXT    NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN IF NOT EXISTS published_year INTEGER;
ALTER TABLE books ADD COLUMN IF NOT EXISTS pages          INTEGER CHECK (pages > 0);
ALTER TABLE books ADD COLUMN IF NOT EXISTS language       TEXT    NOT NULL DEFAULT '';
ALTER TABLE books ADD COLUMN IF NOT EXISTS description    TEXT    NOT NULL DEFAULT '';
-- Tanpa ON DELETE: database menolak menghapus kategori yang masih dipakai buku.
ALTER TABLE books ADD COLUMN IF NOT EXISTS category_id    BIGINT  REFERENCES categories (id);
-- draft = belum tampil untuk pembeli, published = tampil.
ALTER TABLE books ADD COLUMN IF NOT EXISTS status         TEXT    NOT NULL DEFAULT 'published'
    CHECK (status IN ('draft', 'published'));
-- cover = nama file gambar, bukan isinya. Kosong berarti belum ada cover.
ALTER TABLE books ADD COLUMN IF NOT EXISTS cover          TEXT    NOT NULL DEFAULT '';

-- ISBN tidak boleh kembar, tetapi boleh kosong di banyak buku.
CREATE UNIQUE INDEX IF NOT EXISTS books_isbn_unique ON books (isbn) WHERE isbn <> '';

-- Akun pembeli. password_hash kosong berarti customer itu dicatat staf dan belum punya akun.
-- Yang punya akun wajib punya email, karena email dipakai untuk login.
ALTER TABLE customers ADD COLUMN IF NOT EXISTS password_hash TEXT    NOT NULL DEFAULT ''
    CHECK (password_hash = '' OR email <> '');
ALTER TABLE customers ADD COLUMN IF NOT EXISTS token_version INTEGER NOT NULL DEFAULT 0;

-- Satu email hanya untuk satu akun. Customer yang dicatat staf boleh punya email yang sama.
CREATE UNIQUE INDEX IF NOT EXISTS customers_account_email ON customers (lower(email)) WHERE password_hash <> '';

-- orders = pesanan pembeli. name, phone, dan address adalah tujuan pengiriman yang disalin saat
-- memesan, jadi mengubah profil tidak mengubah pesanan lama.
CREATE TABLE IF NOT EXISTS orders (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    customer_id BIGINT      NOT NULL REFERENCES customers (id), -- customer yang punya pesanan tidak bisa dihapus
    status      TEXT        NOT NULL DEFAULT 'menunggu_pembayaran'
        CHECK (status IN ('menunggu_pembayaran', 'diproses', 'dikirim', 'selesai', 'dibatalkan')),
    total       BIGINT      NOT NULL CHECK (total >= 0),
    name        TEXT        NOT NULL,
    phone       TEXT        NOT NULL,
    address     TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS orders_customer ON orders (customer_id);

-- Judul, penulis, dan harga juga disalin, jadi perubahan harga tidak mengubah pesanan lama.
CREATE TABLE IF NOT EXISTS order_items (
    order_id BIGINT  NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
    book_id  BIGINT  NOT NULL REFERENCES books (id), -- buku yang pernah dipesan tidak bisa dihapus
    title    TEXT    NOT NULL,
    author   TEXT    NOT NULL,
    price    BIGINT  NOT NULL CHECK (price >= 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    PRIMARY KEY (order_id, book_id)
);
CREATE INDEX IF NOT EXISTS order_items_book ON order_items (book_id);
