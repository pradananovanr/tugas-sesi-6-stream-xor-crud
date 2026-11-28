package crypto

import (
	"errors"
	"testing"
)

func TestEncryptDecryptSymmetry(t *testing.T) {
	cases := []struct {
		name      string
		plaintext string
		key       string
	}{
		{"lecture_example", "HELLO", "XMCKL"},
		{"nik_digits", "3275011204990001", "KUNCI-RAHASIA-PDP-2026"},
		{"long_utf8", "Jl. Kebon Jeruk No. 45, Jakarta Barat — Data Pribadi!", "kunci"},
		{"empty_plaintext", "", "secret"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cipherHex, err := EncryptHex(tc.plaintext, tc.key)
			if err != nil {
				t.Fatalf("EncryptHex unexpected error: %v", err)
			}
			decrypted, err := DecryptHex(cipherHex, tc.key)
			if err != nil {
				t.Fatalf("DecryptHex unexpected error: %v", err)
			}
			if decrypted != tc.plaintext {
				t.Fatalf("got %q, want %q", decrypted, tc.plaintext)
			}
		})
	}
}

func TestLectureSlideExampleHELLO(t *testing.T) {
	// Matches Sesi 4 slide 18-19: HELLO XOR XMCKL = [16, 8, 15, 7, 3] -> hex "10080f0703"
	cipherHex, err := EncryptHex("HELLO", "XMCKL")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cipherHex != "10080f0703" {
		t.Fatalf("got hex %s, want 10080f0703", cipherHex)
	}

	steps, out, err := TraceXOR("HELLO", "XMCKL", false)
	if err != nil {
		t.Fatalf("TraceXOR unexpected error: %v", err)
	}
	if out != "10080f0703" {
		t.Fatalf("TraceXOR output got %s, want 10080f0703", out)
	}
	wantChars := []string{"DLE", "BS", "SI", "BEL", "ETX"}
	for i, want := range wantChars {
		if steps[i].OutputChar != want {
			t.Fatalf("step %d OutputChar = %s, want %s", i, steps[i].OutputChar, want)
		}
	}
}

func TestWrongKeyProducesDifferentPlaintext(t *testing.T) {
	cipherHex, err := EncryptHex("3275011204990001", "KUNCI-BENAR")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	decrypted, err := DecryptHex(cipherHex, "KUNCI-SALAH")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if decrypted == "3275011204990001" {
		t.Fatal("wrong key should not recover original plaintext")
	}
}

func TestEmptyKeyRejected(t *testing.T) {
	if _, err := EncryptHex("HELLO", ""); !errors.Is(err, ErrEmptyKey) {
		t.Fatalf("expected ErrEmptyKey, got %v", err)
	}
	if _, err := DecryptHex("10080f0703", ""); !errors.Is(err, ErrEmptyKey) {
		t.Fatalf("expected ErrEmptyKey, got %v", err)
	}
}
