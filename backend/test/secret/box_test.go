package secret_test

import (
    "bytes"
    "github.com/hafidluqman50/keplerai-backend/src/secret"
    "testing"
)

func TestBox_SealOpenRoundTrip(t *testing.T) {
    box, err := secret.NewBox("a-long-enough-passphrase")
    if err != nil {
        t.Fatal(err)
    }

    firstSealed, _ := box.Seal("sk-test-123")
    secondSealed, _ := box.Seal("sk-test-123")
    if bytes.Equal(firstSealed, secondSealed) {
        t.Error("expected two seals of one value to differ, got equal")
    }

    if bytes.Contains(firstSealed, []byte("sk-test")) {
        t.Error("expected ciphertext without the plain key, got it inside")
    }

    if got, err := box.Open(firstSealed); err != nil || got != "sk-test-123" {
        t.Fatalf("expected the opened value, got %q (%v)", got, err)
    }

    other, _ := secret.NewBox("a-different-passphrase!")
    if _, err := other.Open(firstSealed); err == nil {
        t.Error("expected another passphrase to fail, got the value")
    }

    if _, err := secret.NewBox("short"); err == nil {
        t.Error("expected a short passphrase refused, got accepted")
    }
}
