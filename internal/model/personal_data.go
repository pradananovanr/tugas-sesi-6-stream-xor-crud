package model

import "time"

type PersonalData struct {
	ID              int64     `json:"id"`
	NamaLengkap     string    `json:"nama_lengkap"`
	NIK             string    `json:"nik"`
	Email           string    `json:"email"`
	NoHP            string    `json:"no_hp"`
	Alamat          string    `json:"alamat"`
	KategoriData    string    `json:"kategori_data"`
	CatatanSensitif string    `json:"catatan_sensitif"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PersonalDataResponse struct {
	ID         int64        `json:"id"`
	Plaintext  PersonalData `json:"plaintext"`
	Ciphertext PersonalData `json:"ciphertext"`
	KeyValid   bool         `json:"key_valid"`
}

type PersonalDataInput struct {
	NamaLengkap     string `json:"nama_lengkap"`
	NIK             string `json:"nik"`
	Email           string `json:"email"`
	NoHP            string `json:"no_hp"`
	Alamat          string `json:"alamat"`
	KategoriData    string `json:"kategori_data"`
	CatatanSensitif string `json:"catatan_sensitif"`
}
