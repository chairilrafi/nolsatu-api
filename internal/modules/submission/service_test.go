package submission

import (
	"strings"
	"testing"

	"nolsatu-api/internal/platform/config"
)

func testConfig() *config.Config {
	return &config.Config{
		MaxOutputChars:    20_000,
		MaxFilesPerSubmit: 5,
		MaxFileBytes:      5 << 20,
	}
}

func validInput() CreateInput {
	return CreateInput{
		UserID:      "u1",
		TrackSlug:   "java",
		ChapterSlug: "pengenalan-java",
		OutputText:  "Hello World",
		Files: []FileInput{{
			Filename:  "Main.java",
			Mime:      "text/x-java-source",
			SizeBytes: 10,
			Data:      []byte("hello"),
		}},
	}
}

func TestValidateInputAccepts(t *testing.T) {
	svc := NewService(nil, nil, nil, testConfig())
	if err := svc.validateInput(validInput()); err != nil {
		t.Fatalf("valid input rejected: %v", err)
	}
}

func TestValidateInputRejectsEmptyOutput(t *testing.T) {
	svc := NewService(nil, nil, nil, testConfig())
	in := validInput()
	in.OutputText = "   "
	if err := svc.validateInput(in); err == nil {
		t.Fatal("expected error for empty output")
	}
}

func TestValidateInputRejectsLongOutput(t *testing.T) {
	svc := NewService(nil, nil, nil, testConfig())
	in := validInput()
	in.OutputText = strings.Repeat("a", 20_001)
	if err := svc.validateInput(in); err == nil {
		t.Fatal("expected error for long output")
	}
}

func TestValidateInputRejectsNoFiles(t *testing.T) {
	svc := NewService(nil, nil, nil, testConfig())
	in := validInput()
	in.Files = nil
	if err := svc.validateInput(in); err == nil {
		t.Fatal("expected error for missing files")
	}
}

func TestValidateInputRejectsTooManyFiles(t *testing.T) {
	svc := NewService(nil, nil, nil, testConfig())
	in := validInput()
	in.Files = make([]FileInput, 6)
	for i := range in.Files {
		in.Files[i] = FileInput{Filename: "a.java", SizeBytes: 1, Data: []byte("x")}
	}
	if err := svc.validateInput(in); err == nil {
		t.Fatal("expected error for too many files")
	}
}

func TestValidateInputRejectsBadExtension(t *testing.T) {
	svc := NewService(nil, nil, nil, testConfig())
	in := validInput()
	in.Files[0].Filename = "virus.exe"
	if err := svc.validateInput(in); err == nil {
		t.Fatal("expected error for disallowed extension")
	}
}

func TestValidateInputRejectsOversizeFile(t *testing.T) {
	svc := NewService(nil, nil, nil, testConfig())
	in := validInput()
	in.Files[0].SizeBytes = 6 << 20
	if err := svc.validateInput(in); err == nil {
		t.Fatal("expected error for oversize file")
	}
}

func TestValidateInputRejectsEmptyFile(t *testing.T) {
	svc := NewService(nil, nil, nil, testConfig())
	in := validInput()
	in.Files[0].SizeBytes = 0
	in.Files[0].Data = nil
	if err := svc.validateInput(in); err == nil {
		t.Fatal("expected error for empty file")
	}
}

func TestObjectPathSanitizes(t *testing.T) {
	got := ObjectPath("ABC-DEF", "SUB-123", 0, "Main.JAVA")
	// Setiap segmen diawali huruf karena validator snake_case Crabvault menolak
	// segmen yang dimulai angka (UUID bisa diawali digit).
	want := "submissions/u_abc_def/s_sub_123/f01.java"
	if got != want {
		t.Fatalf("ObjectPath = %q, want %q", got, want)
	}
}

func TestChecksumStable(t *testing.T) {
	a := Checksum([]byte("hello"))
	b := Checksum([]byte("hello"))
	if a != b {
		t.Fatal("checksum must be stable")
	}
	if a == Checksum([]byte("hellp")) {
		t.Fatal("different data must produce different checksum")
	}
}
