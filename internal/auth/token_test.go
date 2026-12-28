package auth

import (
	"encoding/base64"
	"testing"
)

func TestNewTokenUniqueAndSized(t *testing.T) {
	seen := map[string]struct{}{}
	for i := 0; i < 256; i++ {
		token, err := NewToken()
		if err != nil {
			t.Fatalf("NewToken: %v", err)
		}
		if _, err := base64.RawURLEncoding.DecodeString(token); err != nil {
			t.Fatalf("token %q is not RawURLEncoding base64: %v", token, err)
		}
		if len(token) != 43 {
			t.Fatalf("token length = %d, want 43 (32 bytes RawURLEncoding)", len(token))
		}
		if _, dup := seen[token]; dup {
			t.Fatalf("duplicate token generated")
		}
		seen[token] = struct{}{}
	}
}

func TestTokenHashDeterministicAndDistinct(t *testing.T) {
	token, err := NewToken()
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	if TokenHash(token) != TokenHash(token) {
		t.Fatal("TokenHash is not deterministic")
	}
	if TokenHash(token) == token {
		t.Fatal("TokenHash returned the raw token")
	}
	other, err := NewToken()
	if err != nil {
		t.Fatalf("NewToken: %v", err)
	}
	if TokenHash(token) == TokenHash(other) {
		t.Fatal("distinct tokens hashed to the same value")
	}
	if len(TokenHash(token)) != 64 {
		t.Fatalf("TokenHash length = %d, want 64 hex chars", len(TokenHash(token)))
	}
}
