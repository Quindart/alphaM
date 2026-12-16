package secrets

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func key(b byte) string { return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, 32)) }

func TestSealOpenRoundTrip(t *testing.T) {
	box, err := NewBox(key(1))
	if err != nil {
		t.Fatal(err)
	}
	ct, nonce, err := box.Seal([]byte("sk-ant-secret"), []byte("llm_key:a"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ct, []byte("sk-ant-secret")) {
		t.Fatal("ciphertext contains plaintext")
	}
	pt, err := box.Open(ct, nonce, []byte("llm_key:a"))
	if err != nil || string(pt) != "sk-ant-secret" {
		t.Fatalf("open: %q %v", pt, err)
	}
}

func TestOpenFailsWithWrongKeyOrAAD(t *testing.T) {
	a, _ := NewBox(key(1))
	b, _ := NewBox(key(2))
	ct, nonce, _ := a.Seal([]byte("x"), []byte("llm_key:a"))
	if _, err := b.Open(ct, nonce, []byte("llm_key:a")); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("wrong key: %v", err)
	}
	if _, err := a.Open(ct, nonce, []byte("llm_key:b")); !errors.Is(err, ErrDecrypt) {
		t.Fatalf("wrong aad: %v", err)
	}
}

func TestNoncesAreUnique(t *testing.T) {
	box, _ := NewBox(key(1))
	_, n1, _ := box.Seal([]byte("x"), nil)
	_, n2, _ := box.Seal([]byte("x"), nil)
	if bytes.Equal(n1, n2) {
		t.Fatal("nonce reused")
	}
}

func TestNewBoxValidation(t *testing.T) {
	if _, err := NewBox(""); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("empty: %v", err)
	}
	if _, err := NewBox("not-base64!!"); err == nil {
		t.Fatal("bad base64 accepted")
	}
	if _, err := NewBox(base64.StdEncoding.EncodeToString([]byte("short"))); err == nil {
		t.Fatal("short key accepted")
	}
}
