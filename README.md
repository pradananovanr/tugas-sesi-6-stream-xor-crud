# Simulasi CRUD MySQL dengan Kriptografi Simetris Stream XOR (Golang)

Aplikasi web interaktif berbasis **Golang** dan **MySQL** untuk mensimulasikan proses **CRUD (Create, Read, Update, Delete)** dengan perlindungan data pribadi (*data at rest*) menggunakan algoritma kriptografi simetris **Stream XOR**.

Dibuat untuk memenuhi **Tugas Sesi 6 — Implementasi Kriptografi** (Mata Kuliah Kriptografi dan Steganografi, Program Studi Informatika).

---

## 1. Deskripsi & Konsep Kriptografi

### Mengapa Stream XOR untuk Pelindungan Data Pribadi?
Sesuai materi Sesi 6 mengenai **Pelindungan Data Pribadi (UU No. 27 Tahun 2022 tentang PDP)**, data pribadi mencakup data **Umum** (nama lengkap, kontak) dan data **Spesifik** (data kesehatan, keuangan pribadi, biometrik, dll.). Salah satu kontrol utama perlindungan *data at rest* di database adalah enkripsi kolom sensitif sebelum disimpan ke MySQL.

### Cara Kerja Algoritma Stream XOR
Stream cipher bekerja dengan mengombinasikan setiap byte *plaintext* dengan byte *keystream* menggunakan gerbang logika **XOR** ($\oplus$):

- **Enkripsi**: $C_i = P_i \oplus K_{i \bmod |K|}$
- **Dekripsi**: $P_i = C_i \oplus K_{i \bmod |K|}$

Karena operasi XOR bersifat **simetris / involusi** ($(P \oplus K) \oplus K = P$), proses enkripsi dan dekripsi menggunakan fungsi dan kunci rahasia (*secret key*) yang sama.

> **Contoh Uji (Sesuai Materi Sesi 4):**
> Plaintext `HELLO` (`72 69 76 76 79`) di-XOR dengan Key `XMCKL` (`88 77 67 75 76`) menghasilkan byte `[16, 8, 15, 7, 3]` (`DLE, BS, SI, BEL, ETX`) atau dalam format Hex: `10080f0703`.

Karena hasil byte XOR sering mengandung karakter kontrol ASCII non-printable (termasuk byte `0x00`), aplikasi mengonversi ciphertext biner ke format **Hexadecimal** sebelum disimpan ke kolom `TEXT` di MySQL agar aman dari pemotongan string atau error encoding UTF-8.

---

## 2. Struktur Proyek

```text
tugas-sesi-6-stream-xor-crud/
├── cmd/
│   └── server/
│       ├── main.go                 # Entry point HTTP server & koneksi MySQL
│       └── web/                    # Dashboard UI interaktif (embedded via go:embed)
│           ├── index.html
│           ├── styles.css
│           └── app.js
├── internal/
│   ├── config/
│   │   └── config.go               # Konfigurasi environment (.env / env vars)
│   ├── crypto/
│   │   ├── stream_xor.go           # Implementasi Stream XOR (EncryptHex, DecryptHex, TraceXOR)
│   │   └── stream_xor_test.go      # Unit test simetri & verifikasi contoh slide Sesi 4
│   ├── handler/
│   │   ├── handler.go              # REST API CRUD, XOR Trace, & seeder data PDP
│   │   └── handler_test.go         # Unit test enkripsi/dekripsi field PDP
│   ├── model/
│   │   └── personal_data.go        # Struct model plaintext & ciphertext
│   └── repository/
│       └── mysql_repo.go           # Query CRUD terparameter ke database MySQL
├── database/
│   ├── init.sql                    # Skema DDL awal tabel data_pribadi
│   └── dump_mysql.sql              # Dump MySQL database (skema + data terenkripsi)
├── Dockerfile                      # Multi-stage build image aplikasi Golang
├── .dockerignore
├── docker-compose.yml              # Orkestrasi container MySQL 8.0 + Golang Web App
├── .env.example                    # Contoh konfigurasi environment
├── go.mod
└── README.md
```

---

## 3. Penjelasan Alur CRUD & Kode Program

1. **Create (`POST /api/records`)**
   Input dari form (`nama_lengkap`, `nik`, `email`, `no_hp`, `alamat`, `catatan_sensitif`) divalidasi di `handler.go`, lalu setiap field dienkripsi menggunakan `crypto.EncryptHex(plain, key)` sebelum dieksekusi oleh `MySQLRepository.Create(...)` ke tabel `data_pribadi`.
2. **Read (`GET /api/records`)**
   `MySQLRepository.List(...)` mengambil seluruh baris ciphertext Hex dari MySQL. Handler mendekripsi setiap kolom menggunakan kunci aktif (`X-Encryption-Key` atau default key) dan mengembalikan pasangan `plaintext` serta `ciphertext` agar pengguna bisa membandingkan data aplikasi dan isi mentah di database.
3. **Update (`PUT /api/records/{id}`)**
   Data yang diubah dienkripsi ulang dengan Stream XOR dan diperbarui ke MySQL melalui `MySQLRepository.Update(...)`.
4. **Delete (`DELETE /api/records/{id}`)**
   Menghapus baris data berdasarkan `id` dari MySQL melalui `MySQLRepository.Delete(...)`.
5. **Simulator Bitwise XOR (`POST /api/xor/trace`)**
   Menampilkan proses XOR per-byte (desimal, biner 8-bit, hex, dan label ASCII) untuk keperluan edukasi dan inspeksi tiap record.

---

## 4. Panduan Menjalankan Aplikasi

### Opsi A — Menjalankan Full Stack dengan Docker Compose (Rekomendasi)
Cukup menggunakan **Docker** (Docker Desktop / Docker Engine) tanpa perlu menginstal Go maupun MySQL secara terpisah:

```bash
docker compose up -d --build
```

Perintah tersebut akan membangun image aplikasi Golang (`kripto_app`), menjalankan database MySQL 8.0 (`kripto_mysql`), membuat tabel `data_pribadi`, dan otomatis mengisi 4 data simulasi PDP terenkripsi jika tabel masih kosong.

Buka browser dan akses:
```text
http://localhost:8080
```

*(Opsional)* Jika ingin me-restore langsung dari file dump MySQL:
```bash
docker exec -i kripto_mysql mysql -ukripto_user -pkripto_password db_kriptografi_pdp < database/dump_mysql.sql
```

Untuk menghentikan container:
```bash
docker compose down
```

### Opsi B — Menjalankan Aplikasi Golang Secara Lokal
Prasyarat: **Go** versi 1.25 atau lebih baru dan container MySQL berjalan (`docker compose up -d mysql`).

1. *(Opsional)* Salin konfigurasi environment jika ingin mengubah port, kredensial DB, atau kunci default:
   ```bash
   cp .env.example .env
   ```
2. Jalankan server Golang:
   ```bash
   go run ./cmd/server
   ```
3. Jalankan unit test:
   ```bash
   go test -v ./...
   ```

---

## 5. Cara Membuat Dump MySQL Database

File `database/dump_mysql.sql` dihasilkan langsung dari container MySQL menggunakan perintah `mysqldump`:

```bash
docker exec kripto_mysql mysqldump --no-tablespaces -ukripto_user -pkripto_password --databases db_kriptografi_pdp > database/dump_mysql.sql
```

Jika ingin memverifikasi isi tabel terenkripsi langsung di MySQL:
```bash
docker exec -it kripto_mysql mysql -ukripto_user -pkripto_password -D db_kriptografi_pdp -e "SELECT id, kategori_data, LEFT(nama_lengkap, 24) AS nama_hex, LEFT(nik, 24) AS nik_hex FROM data_pribadi;"
```
