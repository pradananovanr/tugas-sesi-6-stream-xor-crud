CREATE DATABASE IF NOT EXISTS db_kriptografi_pdp
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE db_kriptografi_pdp;

CREATE TABLE IF NOT EXISTS data_pribadi (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama_lengkap TEXT NOT NULL COMMENT 'Nama lengkap terenkripsi Stream XOR (Hex)',
    nik TEXT NOT NULL COMMENT 'NIK terenkripsi Stream XOR (Hex)',
    email TEXT NOT NULL COMMENT 'Email terenkripsi Stream XOR (Hex)',
    no_hp TEXT NOT NULL COMMENT 'Nomor HP terenkripsi Stream XOR (Hex)',
    alamat TEXT NOT NULL COMMENT 'Alamat terenkripsi Stream XOR (Hex)',
    kategori_data VARCHAR(50) NOT NULL DEFAULT 'Umum' COMMENT 'Klasifikasi data sesuai UU No 27 Tahun 2022 ttg PDP',
    catatan_sensitif TEXT NOT NULL COMMENT 'Catatan sensitif terenkripsi Stream XOR (Hex)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
