-- Data dummy untuk latihan. Jangan dipakai di database berisi data asli.
-- Setiap tabel hanya diisi bila masih kosong, jadi aman dijalankan berulang kali.
--
-- Lokal: psql bookstore -f seed.sql
-- VPS:   sudo -u postgres psql bookstore < ~/seed.sql
--        (pakai "<", bukan -f: user postgres tidak bisa membaca /home/<user>)
--
-- Semua user dummy memakai password: rahasia123

INSERT INTO users (name, email, password_hash, role)
SELECT * FROM (VALUES
    ('Andi Pratama',   'andi@toko.id',   '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'admin'),
    ('Budi Santoso',   'budi@toko.id',   '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'staff'),
    ('Citra Lestari',  'citra@toko.id',  '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'staff'),
    ('Dewi Anggraini', 'dewi@toko.id',   '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'staff'),
    ('Eko Saputra',    'eko@toko.id',    '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'admin')
) AS v(name, email, password_hash, role)
WHERE NOT EXISTS (SELECT 1 FROM users);

INSERT INTO books (title, author, price, stock)
SELECT * FROM (VALUES
    ('Laskar Pelangi',                  'Andrea Hirata',             85000, 24),
    ('Sang Pemimpi',                    'Andrea Hirata',             79000, 15),
    ('Edensor',                         'Andrea Hirata',             79000,  9),
    ('Bumi Manusia',                    'Pramoedya Ananta Toer',    132000, 12),
    ('Anak Semua Bangsa',               'Pramoedya Ananta Toer',    125000,  7),
    ('Cantik Itu Luka',                 'Eka Kurniawan',            125000,  6),
    ('Lelaki Harimau',                  'Eka Kurniawan',             98000,  0),
    ('Ronggeng Dukuh Paruk',            'Ahmad Tohari',              89000, 11),
    ('Negeri 5 Menara',                 'Ahmad Fuadi',               95000, 18),
    ('Perahu Kertas',                   'Dee Lestari',              105000, 14),
    ('Supernova: Ksatria, Puteri, dan Bintang Jatuh', 'Dee Lestari', 99000,  5),
    ('Pulang',                          'Leila S. Chudori',         110000,  8),
    ('Laut Bercerita',                  'Leila S. Chudori',         115000, 20),
    ('Hujan',                           'Tere Liye',                 98000, 30),
    ('Bumi',                            'Tere Liye',                 99000, 25),
    ('Filosofi Teras',                  'Henry Manampiring',        108000, 16),
    ('Atomic Habits',                   'James Clear',              118000, 22),
    ('Clean Code',                      'Robert C. Martin',         450000,  3),
    ('The Go Programming Language',     'Alan A. A. Donovan & Brian W. Kernighan', 520000, 4),
    ('Learning Go',                     'Jon Bodner',               480000,  2)
) AS v(title, author, price, stock)
WHERE NOT EXISTS (SELECT 1 FROM books);

INSERT INTO customers (name, email, phone, address)
SELECT * FROM (VALUES
    ('Siti Nurhaliza',  'siti@mail.com',    '081234567801', 'Jl. Merdeka No. 10, Bandung'),
    ('Rudi Hartono',    'rudi@mail.com',    '081234567802', 'Jl. Sudirman No. 45, Jakarta'),
    ('Ayu Wulandari',   'ayu@mail.com',     '081234567803', 'Jl. Malioboro No. 7, Yogyakarta'),
    ('Fajar Nugroho',   'fajar@mail.com',   '081234567804', 'Jl. Pemuda No. 21, Semarang'),
    ('Gita Permata',    'gita@mail.com',    '081234567805', 'Jl. Darmo No. 88, Surabaya'),
    ('Hendra Wijaya',   '',                 '081234567806', 'Jl. Ahmad Yani No. 3, Bekasi'),
    ('Indah Sari',      'indah@mail.com',   '',             'Jl. Gajah Mada No. 12, Medan'),
    ('Joko Susilo',     'joko@mail.com',    '081234567808', ''),
    ('Kartika Dewi',    'kartika@mail.com', '081234567809', 'Jl. Diponegoro No. 5, Denpasar'),
    ('Lukman Hakim',    'lukman@mail.com',  '081234567810', 'Jl. Pahlawan No. 17, Makassar'),
    ('Maya Putri',      'maya@mail.com',    '081234567811', 'Jl. Veteran No. 9, Malang'),
    ('Nanda Pratiwi',   '',                 '',             '')
) AS v(name, email, phone, address)
WHERE NOT EXISTS (SELECT 1 FROM customers);
