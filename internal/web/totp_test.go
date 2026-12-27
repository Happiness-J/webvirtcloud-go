package web

import (
	"bytes"
	"os"
	"testing"
	"time"
)

func TestTOTPRoundTripAndWindow(t *testing.T) {
	secret, err := newTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0).UTC()
	code, ok := totpAt(secret, now)
	if !ok || len(code) != 6 {
		t.Fatalf("code %q ok=%v", code, ok)
	}
	if !validTOTP(secret, code, now.Add(20*time.Second)) {
		t.Fatal("expected current window")
	}
	if !validTOTP(secret, code, now.Add(30*time.Second)) {
		t.Fatal("expected adjacent window")
	}
	if validTOTP(secret, code, now.Add(90*time.Second)) {
		t.Fatal("expected distant code to fail")
	}
	if validTOTP(secret, "12ab56", now) || validTOTP("", code, now) {
		t.Fatal("expected malformed input to fail")
	}
	step, ok := matchedTOTPStep(secret, code, now.Add(20*time.Second))
	if !ok || step != now.Unix()/30 {
		t.Fatalf("step %d ok=%v", step, ok)
	}
	if _, ok := matchedTOTPStep(secret, code, now.Add(90*time.Second)); ok {
		t.Fatal("distant step matched")
	}
}

func TestTokenRoleCannotEscalate(t *testing.T) {
	if allowedTokenRole("viewer", "admin") || allowedTokenRole("operator", "admin") {
		t.Fatal("token role escalated")
	}
	if !allowedTokenRole("operator", "viewer") || !allowedTokenRole("desktop", "desktop") {
		t.Fatal("expected permitted token role")
	}
}

func TestTOTPEnrollmentFlashMatchesManualSecret(t *testing.T) {
	source, err := os.ReadFile("access.go")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(source, []byte("扫码")) {
		t.Fatal("enrollment flash tells the user to scan a code the page does not show")
	}
	if !bytes.Contains(source, []byte("手动添加")) {
		t.Fatal("enrollment flash should tell the user to add the secret manually")
	}
}
