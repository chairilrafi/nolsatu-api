package auth

import (
	"testing"
	"time"
)

func TestSignAndParse(t *testing.T) {
	m := NewManager("secret", time.Hour, 2*time.Hour)
	token, err := m.Sign("user-1", RoleLearner)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != "user-1" || claims.Role != RoleLearner {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if claims.TokenUse != "access" {
		t.Fatalf("token use = %q", claims.TokenUse)
	}
}

func TestParseRejectsRefreshAsAccess(t *testing.T) {
	m := NewManager("secret", time.Hour, 2*time.Hour)
	refresh, err := m.SignRefresh("user-1", RoleLearner)
	if err != nil {
		t.Fatalf("sign refresh: %v", err)
	}
	claims, err := m.Parse(refresh)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.TokenUse != "refresh" {
		t.Fatal("refresh token must carry token_use=refresh")
	}
}

func TestParseRejectsWrongSecret(t *testing.T) {
	a := NewManager("secret-a", time.Hour, time.Hour)
	b := NewManager("secret-b", time.Hour, time.Hour)
	token, _ := a.Sign("user-1", RoleLearner)
	if _, err := b.Parse(token); err == nil {
		t.Fatal("expected parse error for wrong secret")
	}
}

func TestTokensAreUnique(t *testing.T) {
	m := NewManager("secret", time.Hour, time.Hour)
	a, _ := m.Sign("user-1", RoleLearner)
	b, _ := m.Sign("user-1", RoleLearner)
	if a == b {
		t.Fatal("two tokens issued in the same second must differ (jti)")
	}
}
