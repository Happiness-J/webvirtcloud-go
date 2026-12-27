package store

import (
	"context"
	"testing"
	"time"

	"webvirtcloud-go/internal/id"
)

func TestHostAccessAndAPITokenLifecycle(t *testing.T) {
	db := newTestStore(t)
	ctx := context.Background()
	user := User{ID: id.New("user"), Username: "scoped", PasswordHash: "hash", Role: "operator"}
	if err := db.CreateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	host := Host{ID: id.New("host"), Name: "lab", URICiphertext: "cipher", Enabled: true}
	if err := db.CreateHost(ctx, host); err != nil {
		t.Fatal(err)
	}
	if err := db.GrantHostAccess(ctx, user.ID, host.ID); err != nil {
		t.Fatal(err)
	}
	ok, err := db.UserCanAccessHost(ctx, user.ID, host.ID)
	if err != nil || !ok {
		t.Fatalf("access %v %v", ok, err)
	}
	list, err := db.ListHostAccess(ctx, user.ID)
	if err != nil || len(list) != 1 || list[0].HostName != "lab" {
		t.Fatalf("list %#v %v", list, err)
	}
	exp := time.Now().Add(time.Hour)
	token := APIToken{ID: id.New("tok"), UserID: user.ID, Name: "script", TokenHash: "hash-1", Role: "admin", ExpiresAt: &exp}
	if err := db.CreateAPIToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	_, got, err := db.LookupAPIToken(ctx, "hash-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != "operator" || got.Username != "scoped" {
		t.Fatalf("role was not capped: %+v", got)
	}
	if err := db.RevokeAPIToken(ctx, user.ID, token.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := db.LookupAPIToken(ctx, "hash-1"); !IsNotFound(err) {
		t.Fatalf("revoked token still resolved: %v", err)
	}
	past := time.Now().Add(-time.Minute)
	expired := APIToken{ID: id.New("tok"), UserID: user.ID, Name: "expired", TokenHash: "hash-expired", Role: "viewer", ExpiresAt: &past}
	if err := db.CreateAPIToken(ctx, expired); err != nil {
		t.Fatal(err)
	}
	if _, _, err := db.LookupAPIToken(ctx, "hash-expired"); !IsNotFound(err) {
		t.Fatalf("expired token resolved: %v", err)
	}
	listed, err := db.ListAPITokens(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	var sawExpired bool
	for _, item := range listed {
		if item.ID == expired.ID {
			sawExpired = true
			if item.TokenHash != "" || item.Active() {
				t.Fatalf("expired token leaked its secret or stayed active: %+v", item)
			}
		}
	}
	if !sawExpired {
		t.Fatal("expired token disappeared from the account list")
	}
	if err := db.SetTOTPSecret(ctx, user.ID, "SECRET"); err != nil {
		t.Fatal(err)
	}
	loaded, err := db.GetUserByID(ctx, user.ID)
	if err != nil || loaded.TOTPSecret != "SECRET" {
		t.Fatalf("secret %q %v", loaded.TOTPSecret, err)
	}
	if err := db.CreateSession(ctx, "totp-session", user.ID, user.PasswordHash, "csrf", time.Now().Add(time.Hour), "127.0.0.1", "test", 4); err != nil {
		t.Fatal(err)
	}
	step := time.Now().Unix() / 30
	fresh, err := db.ConsumeTOTPStep(ctx, user.ID, step, time.Now())
	if err != nil || !fresh {
		t.Fatalf("first step fresh=%v %v", fresh, err)
	}
	fresh, err = db.ConsumeTOTPStep(ctx, user.ID, step, time.Now())
	if err != nil || fresh {
		t.Fatalf("replayed step fresh=%v %v", fresh, err)
	}
	if err := db.SetTOTPSecret(ctx, user.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetSession(ctx, "totp-session"); !IsNotFound(err) {
		t.Fatalf("session survived totp disable: %v", err)
	}
	fresh, err = db.ConsumeTOTPStep(ctx, user.ID, step, time.Now())
	if err != nil || !fresh {
		t.Fatalf("step survived secret change fresh=%v %v", fresh, err)
	}
}
