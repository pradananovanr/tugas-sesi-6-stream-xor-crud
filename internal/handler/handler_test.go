package handler_test

import (
	"testing"

	"github.com/pradananovanr/tugas-sesi-6-stream-xor-crud/internal/crypto"
)

func TestXORRoundTripForPDPFields(t *testing.T) {
	key := "KUNCI-RAHASIA-PDP-2026"
	fields := []string{
		"Pradana Novan Rianto",
		"3275011204990001",
		"pradana.novan@unsia.ac.id",
		"081234567890",
		"Jl. Kemang Timur No. 18, Jakarta Selatan",
		"Rekam Medis: Alergi penisilin, Golongan Darah O",
	}

	for _, f := range fields {
		cipherHex, err := crypto.EncryptHex(f, key)
		if err != nil {
			t.Fatalf("EncryptHex(%q) error: %v", f, err)
		}
		if cipherHex == f {
			t.Fatalf("ciphertext must not equal plaintext for %q", f)
		}
		plain, err := crypto.DecryptHex(cipherHex, key)
		if err != nil {
			t.Fatalf("DecryptHex error: %v", err)
		}
		if plain != f {
			t.Fatalf("got %q, want %q", plain, f)
		}
	}
}
