package handler

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/pradananovanr/tugas-sesi-6-stream-xor-crud/internal/crypto"
	"github.com/pradananovanr/tugas-sesi-6-stream-xor-crud/internal/model"
	"github.com/pradananovanr/tugas-sesi-6-stream-xor-crud/internal/repository"
)

type Handler struct {
	repo       *repository.MySQLRepository
	defaultKey string
	dbName     string
	staticFS   fs.FS
}

func New(repo *repository.MySQLRepository, defaultKey, dbName string, webFS embed.FS) (*Handler, error) {
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		return nil, err
	}
	return &Handler{
		repo:       repo,
		defaultKey: defaultKey,
		dbName:     dbName,
		staticFS:   sub,
	}, nil
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.handleHealth)
	mux.HandleFunc("GET /api/records", h.handleListRecords)
	mux.HandleFunc("POST /api/records", h.handleCreateRecord)
	mux.HandleFunc("PUT /api/records/{id}", h.handleUpdateRecord)
	mux.HandleFunc("DELETE /api/records/{id}", h.handleDeleteRecord)
	mux.HandleFunc("POST /api/xor/trace", h.handleXORTrace)
	mux.HandleFunc("POST /api/seed", h.handleSeed)
	mux.Handle("/", http.FileServer(http.FS(h.staticFS)))
	return mux
}

func (h *Handler) resolveKey(r *http.Request) string {
	if key := r.Header.Get("X-Encryption-Key"); key != "" {
		return key
	}
	if key := r.URL.Query().Get("key"); key != "" {
		return key
	}
	return h.defaultKey
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	err := h.repo.Ping(r.Context())
	status := "connected"
	code := http.StatusOK
	if err != nil {
		status = "disconnected: " + err.Error()
		code = http.StatusServiceUnavailable
	}
	writeJSON(w, code, map[string]any{
		"status":      status,
		"database":    h.dbName,
		"default_key": h.defaultKey,
		"algorithm":   "Stream XOR (Symmetric)",
	})
}

func (h *Handler) handleListRecords(w http.ResponseWriter, r *http.Request) {
	key := h.resolveKey(r)
	rows, err := h.repo.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	result := make([]model.PersonalDataResponse, 0, len(rows))
	for _, row := range rows {
		result = append(result, buildResponseRow(row, key))
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"records": result,
		"count":   len(result),
		"key":     key,
	})
}

func (h *Handler) handleCreateRecord(w http.ResponseWriter, r *http.Request) {
	var input model.PersonalDataInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}
	if err := validateInput(&input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	key := h.resolveKey(r)
	encrypted, err := encryptRecord(input, key)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := h.repo.Create(r.Context(), encrypted)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	saved, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Data pribadi berhasil dienkripsi dengan Stream XOR dan disimpan ke MySQL",
		"record":  buildResponseRow(saved, key),
	})
}

func (h *Handler) handleUpdateRecord(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "ID data tidak valid")
		return
	}

	var input model.PersonalDataInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}
	if err := validateInput(&input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	key := h.resolveKey(r)
	encrypted, err := encryptRecord(input, key)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	encrypted.ID = id

	if err := h.repo.Update(r.Context(), encrypted); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	updated, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Data pribadi berhasil diperbarui dan dienkripsi ulang di MySQL",
		"record":  buildResponseRow(updated, key),
	})
}

func (h *Handler) handleDeleteRecord(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "ID data tidak valid")
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Data berhasil dihapus dari MySQL",
		"id":      id,
	})
}

func (h *Handler) handleXORTrace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Text string `json:"text"`
		Key  string `json:"key"`
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}
	if req.Key == "" {
		req.Key = h.defaultKey
	}

	isHex := strings.EqualFold(req.Mode, "decrypt")
	steps, output, err := crypto.TraceXOR(req.Text, req.Key, isHex)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"mode":   req.Mode,
		"input":  req.Text,
		"key":    req.Key,
		"output": output,
		"steps":  steps,
	})
}

func (h *Handler) handleSeed(w http.ResponseWriter, r *http.Request) {
	key := h.resolveKey(r)
	inserted, err := SeedSampleData(r.Context(), h.repo, key)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"message":  "Data simulasi PDP berhasil ditambahkan",
		"inserted": inserted,
	})
}

func SeedSampleData(ctx context.Context, repo *repository.MySQLRepository, key string) (int, error) {
	samples := []model.PersonalDataInput{
		{
			NamaLengkap:     "Pradana Novan Rianto",
			NIK:             "3275011204990001",
			Email:           "pradana.novan@unsia.ac.id",
			NoHP:            "081234567890",
			Alamat:          "Jl. Kemang Timur No. 18, Jakarta Selatan",
			KategoriData:    "Umum",
			CatatanSensitif: "Status: Aktif - Mahasiswa Informatika",
		},
		{
			NamaLengkap:     "Siti Rahmawati",
			NIK:             "3174055508980004",
			Email:           "siti.rahma@example.co.id",
			NoHP:            "085699887766",
			Alamat:          "Jl. Margonda Raya No. 102, Depok",
			KategoriData:    "Spesifik",
			CatatanSensitif: "Rekam Medis: Alergi penisilin, Golongan Darah O",
		},
		{
			NamaLengkap:     "Budi Santoso",
			NIK:             "3578092103950002",
			Email:           "budi.santoso@example.id",
			NoHP:            "082144556677",
			Alamat:          "Jl. Diponegoro No. 54, Surabaya",
			KategoriData:    "Spesifik",
			CatatanSensitif: "Data Keuangan: Rekening Payroll 1400099881122",
		},
		{
			NamaLengkap:     "Ayu Lestari",
			NIK:             "3374126711000003",
			Email:           "ayu.lestari@example.org",
			NoHP:            "087811223344",
			Alamat:          "Jl. Pandanaran No. 27, Semarang",
			KategoriData:    "Umum",
			CatatanSensitif: "Kewarganegaraan: WNI, Status: Belum Kawin",
		},
	}

	inserted := 0
	for _, s := range samples {
		enc, err := encryptRecord(s, key)
		if err != nil {
			return inserted, err
		}
		if _, err := repo.Create(ctx, enc); err != nil {
			return inserted, err
		}
		inserted++
	}
	return inserted, nil
}

func validateInput(in *model.PersonalDataInput) error {
	in.NamaLengkap = strings.TrimSpace(in.NamaLengkap)
	in.NIK = strings.TrimSpace(in.NIK)
	in.Email = strings.TrimSpace(in.Email)
	in.NoHP = strings.TrimSpace(in.NoHP)
	in.Alamat = strings.TrimSpace(in.Alamat)
	in.KategoriData = strings.TrimSpace(in.KategoriData)
	in.CatatanSensitif = strings.TrimSpace(in.CatatanSensitif)

	if in.NamaLengkap == "" || in.NIK == "" || in.Email == "" || in.NoHP == "" || in.Alamat == "" {
		return errors.New("nama lengkap, NIK, email, no HP, dan alamat wajib diisi")
	}
	if in.KategoriData != "Spesifik" {
		in.KategoriData = "Umum"
	}
	if in.CatatanSensitif == "" {
		in.CatatanSensitif = "-"
	}
	return nil
}

func encryptRecord(in model.PersonalDataInput, key string) (model.PersonalData, error) {
	fields := []string{in.NamaLengkap, in.NIK, in.Email, in.NoHP, in.Alamat, in.CatatanSensitif}
	encrypted := make([]string, len(fields))
	for i, val := range fields {
		cipherHex, err := crypto.EncryptHex(val, key)
		if err != nil {
			return model.PersonalData{}, err
		}
		encrypted[i] = cipherHex
	}
	return model.PersonalData{
		NamaLengkap:     encrypted[0],
		NIK:             encrypted[1],
		Email:           encrypted[2],
		NoHP:            encrypted[3],
		Alamat:          encrypted[4],
		KategoriData:    in.KategoriData,
		CatatanSensitif: encrypted[5],
	}, nil
}

func buildResponseRow(row model.PersonalData, key string) model.PersonalDataResponse {
	cipherFields := []string{row.NamaLengkap, row.NIK, row.Email, row.NoHP, row.Alamat, row.CatatanSensitif}
	plainFields := make([]string, len(cipherFields))
	valid := true

	for i, hexVal := range cipherFields {
		dec, err := crypto.DecryptHex(hexVal, key)
		if err != nil {
			plainFields[i] = "[Gagal dekripsi: " + err.Error() + "]"
			valid = false
			continue
		}
		if !utf8.ValidString(dec) {
			valid = false
		}
		plainFields[i] = dec
	}

	return model.PersonalDataResponse{
		ID:         row.ID,
		Ciphertext: row,
		KeyValid:   valid,
		Plaintext: model.PersonalData{
			ID:              row.ID,
			NamaLengkap:     plainFields[0],
			NIK:             plainFields[1],
			Email:           plainFields[2],
			NoHP:            plainFields[3],
			Alamat:          plainFields[4],
			KategoriData:    row.KategoriData,
			CatatanSensitif: plainFields[5],
			CreatedAt:       row.CreatedAt,
			UpdatedAt:       row.UpdatedAt,
		},
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
