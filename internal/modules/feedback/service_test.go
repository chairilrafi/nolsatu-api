package feedback

import (
	"strings"
	"testing"
	"time"
)

func TestValidKind(t *testing.T) {
	for _, kind := range []Kind{KindMasukan, KindBug, KindMateri, KindLainnya} {
		if !ValidKind(kind) {
			t.Fatalf("%q should be valid", kind)
		}
	}
	for _, kind := range []Kind{"", "spam", "Masukan"} {
		if ValidKind(kind) {
			t.Fatalf("%q should be invalid", kind)
		}
	}
}

func TestValidStatus(t *testing.T) {
	for _, status := range []Status{StatusNew, StatusRead, StatusArchived} {
		if !ValidStatus(status) {
			t.Fatalf("%q should be valid", status)
		}
	}
	if ValidStatus("deleted") {
		t.Fatal("deleted should not be a triage status")
	}
}

func svc() *Service { return NewService(nil, Config{}) }

func valid() CreateInput {
	return CreateInput{
		Kind:    KindMasukan,
		Name:    "Kiki",
		Email:   "kiki@contoh.id",
		Message: "Bab 3 bagian instalasi JDK bisa ditambah contoh output.",
	}
}

func TestValidateAccepts(t *testing.T) {
	if err := svc().validate(valid()); err != nil {
		t.Fatalf("valid input rejected: %v", err)
	}
}

func TestValidateRejectsShortName(t *testing.T) {
	in := valid()
	in.Name = "K"
	if err := svc().validate(in); err == nil {
		t.Fatal("expected error for short name")
	}
}

func TestValidateRejectsLongName(t *testing.T) {
	in := valid()
	in.Name = strings.Repeat("a", 61)
	if err := svc().validate(in); err == nil {
		t.Fatal("expected error for long name")
	}
}

func TestValidateRejectsBadEmail(t *testing.T) {
	for _, email := range []string{"kiki", "kiki@", "@contoh.id", ""} {
		in := valid()
		in.Email = email
		if err := svc().validate(in); err == nil {
			t.Fatalf("expected error for email %q", email)
		}
	}
}

func TestValidateRejectsShortMessage(t *testing.T) {
	in := valid()
	in.Message = strings.Repeat("a", 19)
	if err := svc().validate(in); err == nil {
		t.Fatal("expected error for short message")
	}
}

func TestValidateRejectsLongMessage(t *testing.T) {
	in := valid()
	in.Message = strings.Repeat("a", 2001)
	if err := svc().validate(in); err == nil {
		t.Fatal("expected error for long message")
	}
}

func TestValidateCountsRunes(t *testing.T) {
	in := valid()
	// 20 runes, 60 bytes: must pass because the limit is on characters.
	in.Message = strings.Repeat("é", 20)
	if err := svc().validate(in); err != nil {
		t.Fatalf("multi-byte message rejected: %v", err)
	}
}

func TestValidateRejectsUnknownKind(t *testing.T) {
	in := valid()
	in.Kind = "spam"
	if err := svc().validate(in); err == nil {
		t.Fatal("expected error for unknown kind")
	}
}

func TestHashIPIsStableAndNotReversible(t *testing.T) {
	a := HashIP("10.0.0.4")
	b := HashIP("10.0.0.4")
	if a != b {
		t.Fatal("hash should be stable")
	}
	if strings.Contains(a, "10.0.0.4") {
		t.Fatal("hash should not contain the raw address")
	}
	if HashIP("") != "" {
		t.Fatal("empty ip should hash to empty")
	}
	if HashIP("10.0.0.5") == a {
		t.Fatal("different ips should differ")
	}
	if len(a) != 32 {
		t.Fatalf("hash length = %d, want 32", len(a))
	}
}

func TestNewServiceDefaults(t *testing.T) {
	s := NewService(nil, Config{})
	if s.cfg.Cooldown != 30*time.Second {
		t.Fatalf("cooldown = %v, want 30s", s.cfg.Cooldown)
	}
	if s.cfg.MaxPerDay != 20 {
		t.Fatalf("max per day = %d, want 20", s.cfg.MaxPerDay)
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("abcdef", 3); got != "abc" {
		t.Fatalf("truncate = %q", got)
	}
	if got := truncate("abc", 10); got != "abc" {
		t.Fatalf("truncate should keep short strings, got %q", got)
	}
	if got := truncate("éééé", 2); got != "éé" {
		t.Fatalf("truncate should be rune aware, got %q", got)
	}
}

func TestNilIfEmpty(t *testing.T) {
	if nilIfEmpty("") != nil {
		t.Fatal("empty should be nil")
	}
	if got := nilIfEmpty("x"); got == nil || *got != "x" {
		t.Fatal("non-empty should be returned")
	}
}
