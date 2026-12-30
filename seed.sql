-- Data dummy untuk latihan. Jangan dipakai di database berisi data asli.
-- Setiap tabel hanya diisi bila masih kosong, jadi aman dijalankan berulang kali.
--
-- Lokal: psql bookstore -f seed.sql
-- VPS:   sudo -u postgres psql bookstore < ~/seed.sql
--        (pakai "<", bukan -f: user postgres tidak bisa membaca /home/<user>)
--
-- Semua user dummy, dan akun pembeli siti@mail.com, memakai password: rahasia123

INSERT INTO users (name, email, password_hash, role)
SELECT * FROM (VALUES
    ('Andi Pratama',   'andi@toko.id',   '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'admin'),
    ('Budi Santoso',   'budi@toko.id',   '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'staff'),
    ('Citra Lestari',  'citra@toko.id',  '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'staff'),
    ('Dewi Anggraini', 'dewi@toko.id',   '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'staff'),
    ('Eko Saputra',    'eko@toko.id',    '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC', 'admin')
) AS v(name, email, password_hash, role)
WHERE NOT EXISTS (SELECT 1 FROM users);

INSERT INTO categories (name, slug)
SELECT * FROM (VALUES
    ('Novel',                  'novel'),
    ('Fiksi Sejarah',          'fiksi-sejarah'),
    ('Roman',                  'roman'),
    ('Fantasi & Fiksi Ilmiah', 'fantasi-fiksi-ilmiah'),
    ('Pengembangan Diri',      'pengembangan-diri'),
    ('Pemrograman',            'pemrograman')
) AS v(name, slug)
WHERE NOT EXISTS (SELECT 1 FROM categories);

-- Penerbit, tahun, dan jumlah halaman hanya perkiraan untuk latihan. ISBN sengaja dikosongkan.
-- Gambar cover-nya buatan sendiri dan ada di folder seed_covers/, bukan cover asli dari penerbit.
INSERT INTO books (title, author, price, stock, category_id, publisher, published_year, pages, language, description, cover)
SELECT v.title, v.author, v.price, v.stock, c.id, v.publisher, v.published_year, v.pages, v.language, v.description, v.cover
FROM (VALUES
    (1, 'Laskar Pelangi', 'Andrea Hirata', 85000, 24, 'novel', 'Bentang Pustaka', 2005, 529, 'Indonesia',
     'Sepuluh anak Belitung bersekolah di gedung yang hampir roboh, ditemani dua guru yang tidak mau menyerah. Cerita tentang persahabatan, mimpi, dan harga sebuah pendidikan.',
     'laskar-pelangi.png'),
    (2, 'Sang Pemimpi', 'Andrea Hirata', 79000, 15, 'novel', 'Bentang Pustaka', 2006, 292, 'Indonesia',
     'Ikal dan Arai bekerja sejak subuh sambil bersekolah, dan tetap berani bermimpi kuliah sampai ke Prancis. Lanjutan kisah Laskar Pelangi.',
     'sang-pemimpi.png'),
    (3, 'Edensor', 'Andrea Hirata', 79000, 9, 'novel', 'Bentang Pustaka', 2007, 290, 'Indonesia',
     'Ikal dan Arai akhirnya tiba di Eropa. Perjalanan mereka penuh kejutan, dari ruang kuliah sampai jalanan kota-kota asing.',
     'edensor.png'),
    (4, 'Bumi Manusia', 'Pramoedya Ananta Toer', 132000, 12, 'fiksi-sejarah', 'Lentera Dipantara', 2005, 535, 'Indonesia',
     'Minke, pelajar pribumi di Hindia Belanda, jatuh cinta kepada Annelies dan belajar melihat ketidakadilan di sekelilingnya. Buku pertama Tetralogi Buru.',
     'bumi-manusia.png'),
    (5, 'Anak Semua Bangsa', 'Pramoedya Ananta Toer', 125000, 7, 'fiksi-sejarah', 'Lentera Dipantara', 2006, 536, 'Indonesia',
     'Setelah kehilangan besar, Minke mulai mengenal bangsanya sendiri lewat petani, wartawan, dan sahabat dari negeri lain. Buku kedua Tetralogi Buru.',
     'anak-semua-bangsa.png'),
    (6, 'Cantik Itu Luka', 'Eka Kurniawan', 125000, 6, 'fiksi-sejarah', 'Gramedia Pustaka Utama', 2004, 505, 'Indonesia',
     'Dewi Ayu bangkit dari kuburnya setelah dua puluh satu tahun. Dari sana terbuka sejarah keluarga yang getir, lucu, dan ganjil di sebuah kota pesisir.',
     'cantik-itu-luka.png'),
    (7, 'Lelaki Harimau', 'Eka Kurniawan', 98000, 0, 'novel', 'Gramedia Pustaka Utama', 2004, 192, 'Indonesia',
     'Margio membunuh tetangganya, dan mengaku ada harimau di dalam dirinya. Cerita mundur pelan-pelan untuk mencari sebabnya.',
     'lelaki-harimau.png'),
    (8, 'Ronggeng Dukuh Paruk', 'Ahmad Tohari', 89000, 11, 'fiksi-sejarah', 'Gramedia Pustaka Utama', 2003, 408, 'Indonesia',
     'Srintil menjadi ronggeng kebanggaan desanya, sementara Rasus melihat perempuan yang ia sayangi semakin jauh. Berlatar pedesaan Jawa tahun 1960-an.',
     'ronggeng-dukuh-paruk.png'),
    (9, 'Negeri 5 Menara', 'Ahmad Fuadi', 95000, 18, 'novel', 'Gramedia Pustaka Utama', 2009, 424, 'Indonesia',
     'Alif masuk pesantren dengan setengah hati, lalu bertemu lima sahabat yang mengubah cara pandangnya. Mantranya sederhana: siapa yang bersungguh-sungguh akan berhasil.',
     'negeri-5-menara.png'),
    (10, 'Perahu Kertas', 'Dee Lestari', 105000, 14, 'roman', 'Bentang Pustaka', 2009, 444, 'Indonesia',
     'Kugy ingin menulis dongeng dan Keenan ingin melukis. Keduanya saling menemukan, lalu berkali-kali terpisah oleh pilihan hidup.',
     'perahu-kertas.png'),
    (11, 'Supernova: Ksatria, Puteri, dan Bintang Jatuh', 'Dee Lestari', 99000, 5, 'fantasi-fiksi-ilmiah', 'Bentang Pustaka', 2012, 344, 'Indonesia',
     'Dua penulis merancang sebuah cerita yang ternyata bersinggungan dengan kehidupan nyata. Sains, cinta, dan takdir bertemu di satu titik.',
     'supernova.png'),
    (12, 'Pulang', 'Leila S. Chudori', 110000, 8, 'fiksi-sejarah', 'Kepustakaan Populer Gramedia', 2012, 464, 'Indonesia',
     'Dimas Suryo tidak bisa kembali ke Indonesia dan membuka restoran di Paris. Puluhan tahun kemudian, putrinya datang ke Jakarta mencari jejak keluarganya.',
     'pulang.png'),
    (13, 'Laut Bercerita', 'Leila S. Chudori', 115000, 20, 'fiksi-sejarah', 'Kepustakaan Populer Gramedia', 2017, 394, 'Indonesia',
     'Biru Laut dan kawan-kawannya hilang di masa akhir Orde Baru. Adiknya terus mencari jawaban bersama keluarga yang ditinggalkan.',
     'laut-bercerita.png'),
    (14, 'Hujan', 'Tere Liye', 98000, 30, 'fantasi-fiksi-ilmiah', 'Gramedia Pustaka Utama', 2016, 320, 'Indonesia',
     'Setelah bencana besar mengubah dunia, Lail ingin menghapus kenangan tentang hujan dan tentang seseorang. Kisah tentang melupakan dan menerima.',
     'hujan.png'),
    (15, 'Bumi', 'Tere Liye', 99000, 25, 'fantasi-fiksi-ilmiah', 'Gramedia Pustaka Utama', 2014, 440, 'Indonesia',
     'Raib bisa menghilang sejak kecil. Bersama Seli dan Ali, ia menemukan bahwa dunia yang dikenalnya bukan satu-satunya.',
     'bumi.png'),
    (16, 'Filosofi Teras', 'Henry Manampiring', 108000, 16, 'pengembangan-diri', 'Penerbit Buku Kompas', 2018, 346, 'Indonesia',
     'Pengantar filsafat Stoa untuk kehidupan sehari-hari: memisahkan hal yang bisa dan tidak bisa dikendalikan, supaya pikiran lebih tenang.',
     'filosofi-teras.png'),
    (17, 'Atomic Habits', 'James Clear', 118000, 22, 'pengembangan-diri', 'Gramedia Pustaka Utama', 2019, 352, 'Indonesia',
     'Panduan membangun kebiasaan baik lewat perubahan kecil yang dilakukan terus-menerus, dan cara membuat kebiasaan buruk sulit diulang.',
     'atomic-habits.png'),
    (18, 'Clean Code', 'Robert C. Martin', 450000, 3, 'pemrograman', 'Prentice Hall', 2008, 464, 'Inggris',
     'Cara menulis kode yang mudah dibaca dan dirawat orang lain, lengkap dengan contoh sebelum dan sesudah dirapikan.',
     'clean-code.png'),
    (19, 'The Go Programming Language', 'Alan A. A. Donovan & Brian W. Kernighan', 520000, 4, 'pemrograman', 'Addison-Wesley', 2015, 400, 'Inggris',
     'Pengantar menyeluruh bahasa Go, dari tipe data dasar sampai goroutine, channel, dan testing.',
     'the-go-programming-language.png'),
    (20, 'Learning Go', 'Jon Bodner', 480000, 2, 'pemrograman', 'O''Reilly Media', 2024, 494, 'Inggris',
     'Belajar Go dengan gaya yang lazim dipakai programmer Go: kapan memakai interface, bagaimana menangani error, dan cara menulis test.',
     'learning-go.png')
) AS v(no, title, author, price, stock, category, publisher, published_year, pages, language, description, cover)
LEFT JOIN categories c ON c.slug = v.category
WHERE NOT EXISTS (SELECT 1 FROM books)
ORDER BY v.no;

-- Siti punya akun pembeli, untuk mencoba POST /store/auth/login. Customer lain dicatat staf, tanpa akun.
INSERT INTO customers (name, email, phone, address, password_hash)
SELECT v.*, CASE WHEN v.email = 'siti@mail.com'
    THEN '$2a$10$pcU4JxMw1hhe5MEfS8c.hOjOVChJzUkCTsmWhlq3Rxt06fDg1saxC' ELSE '' END
FROM (VALUES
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

-- Pesanan contoh. Stok buku di atas sudah dianggap berkurang.
INSERT INTO orders (customer_id, status, total, name, phone, address, created_at, updated_at)
SELECT c.id, v.status, v.total, c.name, c.phone, c.address, now() - v.age, now() - v.age / 2
FROM (VALUES
    (1, 'siti@mail.com', 'selesai',             164000, interval '20 days'),
    (2, 'rudi@mail.com', 'dikirim',             450000, interval '4 days'),
    (3, 'siti@mail.com', 'diproses',            132000, interval '2 days'),
    (4, 'gita@mail.com', 'dibatalkan',          105000, interval '2 days'),
    (5, 'ayu@mail.com',  'menunggu_pembayaran', 196000, interval '5 hours'),
    (6, 'siti@mail.com', 'menunggu_pembayaran', 118000, interval '1 hour')
) AS v(no, email, status, total, age)
JOIN customers c ON c.email = v.email
WHERE NOT EXISTS (SELECT 1 FROM orders)
ORDER BY v.no;

INSERT INTO order_items (order_id, book_id, title, author, price, quantity)
SELECT o.id, b.id, b.title, b.author, b.price, v.quantity
FROM (VALUES
    ('selesai',             164000, 'Laskar Pelangi', 1),
    ('selesai',             164000, 'Sang Pemimpi',   1),
    ('dikirim',             450000, 'Clean Code',     1),
    ('diproses',            132000, 'Bumi Manusia',   1),
    ('dibatalkan',          105000, 'Perahu Kertas',  1),
    ('menunggu_pembayaran', 196000, 'Hujan',          2),
    ('menunggu_pembayaran', 118000, 'Atomic Habits',  1)
) AS v(status, total, title, quantity)
JOIN orders o ON o.status = v.status AND o.total = v.total
JOIN books b ON b.title = v.title
WHERE NOT EXISTS (SELECT 1 FROM order_items);
