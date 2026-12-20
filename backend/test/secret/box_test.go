package secret_test

import (
	"bytes"
	"testing"

	"github.com/hafidluqman50/keplerai-backend/src/secret"
)

func TestSealOpenRoundTrip(t *testing.T) {
	b, err := secret.NewBox("a-long-enough-passphrase")
	if err != nil {
		t.Fatal(err)
	}
	s1, _ := b.Seal("sk-test-123")
	s2, _ := b.Seal("sk-test-123")
	if bytes.Equal(s1, s2) {
		t.Error("two seals of the same value must differ (random nonce)")
	}
	if bytes.Contains(s1, []byte("sk-test")) {
		t.Error("ciphertext contains the plain key")
	}
	if got, err := b.Open(s1); err != nil || got != "sk-test-123" {
		t.Fatalf("got %q, %v", got, err)
	}
	other, _ := secret.NewBox("a-different-passphrase!")
	if _, err := other.Open(s1); err == nil {
		t.Error("a different passphrase must not open the value")
	}
	if _, err := secret.NewBox("short"); err == nil {
		t.Error("short passphrase must be refused")
	}
}
