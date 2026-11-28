package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/pradananovanr/tugas-sesi-6-stream-xor-crud/internal/model"
)

var ErrNotFound = errors.New("data tidak ditemukan")

type MySQLRepository struct {
	db *sql.DB
}

func NewMySQLRepository(ctx context.Context, db *sql.DB) (*MySQLRepository, error) {
	repo := &MySQLRepository{db: db}
	if err := repo.ensureSchema(ctx); err != nil {
		return nil, err
	}
	return repo, nil
}

func (r *MySQLRepository) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return r.db.PingContext(ctx)
}

func (r *MySQLRepository) ensureSchema(ctx context.Context) error {
	const query = `
CREATE TABLE IF NOT EXISTS data_pribadi (
    id INT AUTO_INCREMENT PRIMARY KEY,
    nama_lengkap TEXT NOT NULL,
    nik TEXT NOT NULL,
    email TEXT NOT NULL,
    no_hp TEXT NOT NULL,
    alamat TEXT NOT NULL,
    kategori_data VARCHAR(50) NOT NULL DEFAULT 'Umum',
    catatan_sensitif TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`
	_, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return fmt.Errorf("gagal inisialisasi tabel data_pribadi: %w", err)
	}
	return nil
}

func (r *MySQLRepository) List(ctx context.Context) ([]model.PersonalData, error) {
	const query = `
SELECT id, nama_lengkap, nik, email, no_hp, alamat, kategori_data, catatan_sensitif, created_at, updated_at
FROM data_pribadi
ORDER BY id DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar data: %w", err)
	}
	defer rows.Close()

	records := make([]model.PersonalData, 0)
	for rows.Next() {
		var item model.PersonalData
		if err := rows.Scan(
			&item.ID,
			&item.NamaLengkap,
			&item.NIK,
			&item.Email,
			&item.NoHP,
			&item.Alamat,
			&item.KategoriData,
			&item.CatatanSensitif,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("gagal membaca baris data: %w", err)
		}
		records = append(records, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi data: %w", err)
	}
	return records, nil
}

func (r *MySQLRepository) GetByID(ctx context.Context, id int64) (model.PersonalData, error) {
	const query = `
SELECT id, nama_lengkap, nik, email, no_hp, alamat, kategori_data, catatan_sensitif, created_at, updated_at
FROM data_pribadi
WHERE id = ?`

	var item model.PersonalData
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.NamaLengkap,
		&item.NIK,
		&item.Email,
		&item.NoHP,
		&item.Alamat,
		&item.KategoriData,
		&item.CatatanSensitif,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.PersonalData{}, ErrNotFound
	}
	if err != nil {
		return model.PersonalData{}, fmt.Errorf("gagal mengambil data id=%d: %w", id, err)
	}
	return item, nil
}

func (r *MySQLRepository) Create(ctx context.Context, item model.PersonalData) (int64, error) {
	const query = `
INSERT INTO data_pribadi (nama_lengkap, nik, email, no_hp, alamat, kategori_data, catatan_sensitif)
VALUES (?, ?, ?, ?, ?, ?, ?)`

	res, err := r.db.ExecContext(
		ctx,
		query,
		item.NamaLengkap,
		item.NIK,
		item.Email,
		item.NoHP,
		item.Alamat,
		item.KategoriData,
		item.CatatanSensitif,
	)
	if err != nil {
		return 0, fmt.Errorf("gagal menyimpan data ke MySQL: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("gagal mendapatkan last insert id: %w", err)
	}
	return id, nil
}

func (r *MySQLRepository) Update(ctx context.Context, item model.PersonalData) error {
	const query = `
UPDATE data_pribadi
SET nama_lengkap = ?, nik = ?, email = ?, no_hp = ?, alamat = ?, kategori_data = ?, catatan_sensitif = ?
WHERE id = ?`

	res, err := r.db.ExecContext(
		ctx,
		query,
		item.NamaLengkap,
		item.NIK,
		item.Email,
		item.NoHP,
		item.Alamat,
		item.KategoriData,
		item.CatatanSensitif,
		item.ID,
	)
	if err != nil {
		return fmt.Errorf("gagal memperbarui data id=%d: %w", item.ID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa rows affected: %w", err)
	}
	if affected == 0 {
		// Verify whether the row actually exists (MySQL returns 0 if values were identical).
		if _, lookupErr := r.GetByID(ctx, item.ID); lookupErr != nil {
			return lookupErr
		}
	}
	return nil
}

func (r *MySQLRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM data_pribadi WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("gagal menghapus data id=%d: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("gagal memeriksa rows affected: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
