package crypto

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// ErrEmptyKey is returned when an empty encryption/decryption key is provided.
var ErrEmptyKey = errors.New("kunci enkripsi tidak boleh kosong")

// XORStep represents a single byte transformation in the Stream XOR cipher.
type XORStep struct {
	Index      int    `json:"index"`
	InputChar  string `json:"input_char"`
	InputDec   byte   `json:"input_dec"`
	InputBin   string `json:"input_bin"`
	InputHex   string `json:"input_hex"`
	KeyChar    string `json:"key_char"`
	KeyDec     byte   `json:"key_dec"`
	KeyBin     string `json:"key_bin"`
	OutputChar string `json:"output_char"`
	OutputDec  byte   `json:"output_dec"`
	OutputBin  string `json:"output_bin"`
	OutputHex  string `json:"output_hex"`
}

// XORBytes performs symmetric Stream XOR between data bytes and key bytes.
// When data is longer than key, the keystream repeats cyclically (key[i % len(key)]).
// Because XOR is an involution ((P ^ K) ^ K = P), the same function handles
// both encryption and decryption.
func XORBytes(data, key []byte) ([]byte, error) {
	if len(key) == 0 {
		return nil, ErrEmptyKey
	}
	out := make([]byte, len(data))
	for i, b := range data {
		out[i] = b ^ key[i%len(key)]
	}
	return out, nil
}

// EncryptHex encrypts UTF-8 plaintext using Stream XOR and encodes the resulting
// ciphertext bytes as a lowercase hexadecimal string for safe storage in MySQL.
func EncryptHex(plaintext, key string) (string, error) {
	cipherBytes, err := XORBytes([]byte(plaintext), []byte(key))
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(cipherBytes), nil
}

// DecryptHex decodes a hexadecimal ciphertext string from MySQL and decrypts it
// back to plaintext using Stream XOR with the symmetric key.
func DecryptHex(cipherHex, key string) (string, error) {
	cipherBytes, err := hex.DecodeString(strings.TrimSpace(cipherHex))
	if err != nil {
		return "", fmt.Errorf("format ciphertext hex tidak valid: %w", err)
	}
	plainBytes, err := XORBytes(cipherBytes, []byte(key))
	if err != nil {
		return "", err
	}
	return string(plainBytes), nil
}

// TraceXOR generates a byte-by-byte breakdown of the Stream XOR operation.
// If isHexInput is true, input is parsed as hex (for decryption visualization).
func TraceXOR(input, key string, isHexInput bool) ([]XORStep, string, error) {
	keyBytes := []byte(key)
	if len(keyBytes) == 0 {
		return nil, "", ErrEmptyKey
	}

	var dataBytes []byte
	var err error
	if isHexInput {
		dataBytes, err = hex.DecodeString(strings.TrimSpace(input))
		if err != nil {
			return nil, "", fmt.Errorf("format hex tidak valid: %w", err)
		}
	} else {
		dataBytes = []byte(input)
	}

	outBytes, err := XORBytes(dataBytes, keyBytes)
	if err != nil {
		return nil, "", err
	}

	steps := make([]XORStep, len(dataBytes))
	for i, b := range dataBytes {
		kb := keyBytes[i%len(keyBytes)]
		ob := outBytes[i]
		steps[i] = XORStep{
			Index:      i,
			InputChar:  formatByteLabel(b),
			InputDec:   b,
			InputBin:   fmt.Sprintf("%08b", b),
			InputHex:   fmt.Sprintf("%02x", b),
			KeyChar:    formatByteLabel(kb),
			KeyDec:     kb,
			KeyBin:     fmt.Sprintf("%08b", kb),
			OutputChar: formatByteLabel(ob),
			OutputDec:  ob,
			OutputBin:  fmt.Sprintf("%08b", ob),
			OutputHex:  fmt.Sprintf("%02x", ob),
		}
	}

	if isHexInput {
		return steps, string(outBytes), nil
	}
	return steps, hex.EncodeToString(outBytes), nil
}

var asciiControlNames = [32]string{
	"NUL", "SOH", "STX", "ETX", "EOT", "ENQ", "ACK", "BEL",
	"BS", "TAB", "LF", "VT", "FF", "CR", "SO", "SI",
	"DLE", "DC1", "DC2", "DC3", "DC4", "NAK", "SYN", "ETB",
	"CAN", "EM", "SUB", "ESC", "FS", "GS", "RS", "US",
}

func formatByteLabel(b byte) string {
	if b < 32 {
		return asciiControlNames[b]
	}
	if b == 32 {
		return "SPACE"
	}
	if b == 127 {
		return "DEL"
	}
	if b > 127 {
		return fmt.Sprintf("0x%02X", b)
	}
	return string(b)
}
