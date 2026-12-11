package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func sign(secret, body string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestValidSignature(t *testing.T) {
	body := []byte(`{"ref":"refs/heads/main"}`)

	if !validSignature("rahasia", body, sign("rahasia", string(body))) {
		t.Fatal("tanda tangan benar seharusnya valid")
	}

	for name, header := range map[string]string{
		"secret lain":  sign("lain", string(body)),
		"tanpa awalan": hex.EncodeToString([]byte("x")),
		"bukan hex":    "sha256=zzzz",
		"kosong":       "",
	} {
		if validSignature("rahasia", body, header) {
			t.Errorf("%s seharusnya ditolak", name)
		}
	}

	if validSignature("rahasia", []byte("diubah"), sign("rahasia", string(body))) {
		t.Fatal("body berubah seharusnya ditolak")
	}
}
