package tools

import "testing"

func TestHashPasswordProducesVerifiableBcryptHash(t *testing.T) {
	hash, err := HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	if !IsPasswordHash(hash) {
		t.Fatalf("hash is not recognized as bcrypt: %s", hash)
	}
	if !VerifyPassword(hash, "secret") {
		t.Fatal("correct password rejected")
	}
	if VerifyPassword(hash, "wrong") {
		t.Fatal("wrong password accepted")
	}
	if IsLegacyPlaintextPassword(hash) {
		t.Fatal("bcrypt hash must not be treated as plaintext")
	}
}

func TestVerifyPasswordSupportsLegacyPlaintext(t *testing.T) {
	if !VerifyPassword("plain-secret", "plain-secret") {
		t.Fatal("legacy plaintext password rejected")
	}
	if VerifyPassword("plain-secret", "other") {
		t.Fatal("wrong plaintext password accepted")
	}
	if !IsLegacyPlaintextPassword("plain-secret") {
		t.Fatal("plaintext should be migratable")
	}
}
