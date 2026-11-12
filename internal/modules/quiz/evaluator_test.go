package quiz

import "testing"

func TestEvalMCQ(t *testing.T) {
	prompt := []byte(`{"question":"1+1?","options":[{"id":"a","text":"1"},{"id":"b","text":"2"}]}`)
	answer := []byte(`{"option_id":"b"}`)

	ok, pts := Evaluate("mcq", prompt, answer, []byte(`{"option_id":"b"}`), 2)
	if !ok || pts != 2 {
		t.Fatalf("expected correct 2 pts, got %v %v", ok, pts)
	}
	ok, pts = Evaluate("mcq", prompt, answer, []byte(`{"option_id":"a"}`), 2)
	if ok || pts != 0 {
		t.Fatalf("expected wrong 0 pts, got %v %v", ok, pts)
	}
	ok, _ = Evaluate("mcq", prompt, answer, []byte(`{}`), 2)
	if ok {
		t.Fatal("missing option_id must be wrong")
	}
}

func TestEvalTrueFalse(t *testing.T) {
	prompt := []byte(`{"statement":"Java butuh titik koma"}`)
	answer := []byte(`{"value":true}`)

	ok, _ := Evaluate("true_false", prompt, answer, []byte(`{"value":true}`), 1)
	if !ok {
		t.Fatal("expected true")
	}
	ok, _ = Evaluate("true_false", prompt, answer, []byte(`{"value":false}`), 1)
	if ok {
		t.Fatal("expected false")
	}
}

func TestEvalFillPartialCredit(t *testing.T) {
	prompt := []byte(`{"segments":[{"type":"text","value":"HP hero: "},{"type":"blank","id":"b1"},{"type":"text","value":" dan "},{"type":"blank","id":"b2"}]}`)
	answer := []byte(`{"blanks":{"b1":{"answers":["2600"]},"b2":{"answers":["Layla","layla"]}}}`)

	// Both correct.
	ok, pts := Evaluate("fill", prompt, answer, []byte(`{"blanks":{"b1":"2600","b2":"layla"}}`), 4)
	if !ok || pts != 4 {
		t.Fatalf("expected full credit, got %v %v", ok, pts)
	}
	// One of two correct → half credit, not fully correct.
	ok, pts = Evaluate("fill", prompt, answer, []byte(`{"blanks":{"b1":"2600","b2":"Gusion"}}`), 4)
	if ok {
		t.Fatal("partial fill must not be marked fully correct")
	}
	if pts != 2 {
		t.Fatalf("expected 2 pts partial, got %v", pts)
	}
	// Empty answer → zero.
	ok, pts = Evaluate("fill", prompt, answer, []byte(`{"blanks":{}}`), 4)
	if ok || pts != 0 {
		t.Fatalf("expected zero, got %v %v", ok, pts)
	}
}

func TestEvalFillCaseSensitive(t *testing.T) {
	prompt := []byte(`{"segments":[{"type":"blank","id":"b1"}]}`)
	answer := []byte(`{"blanks":{"b1":{"answers":["Layla"],"case_sensitive":true}}}`)

	ok, _ := Evaluate("fill", prompt, answer, []byte(`{"blanks":{"b1":"layla"}}`), 1)
	if ok {
		t.Fatal("case-sensitive must reject lowercase")
	}
	ok, _ = Evaluate("fill", prompt, answer, []byte(`{"blanks":{"b1":"Layla"}}`), 1)
	if !ok {
		t.Fatal("exact case must pass")
	}
}

func TestEvalShortAnswerKeywords(t *testing.T) {
	prompt := []byte(`{"question":"Sebutkan dua tipe data angka di Java"}`)
	answer := []byte(`{"keywords":["int","double"]}`)

	ok, _ := Evaluate("short_answer", prompt, answer, []byte(`{"value":"int dan double"}`), 2)
	if !ok {
		t.Fatal("expected keywords found")
	}
	ok, _ = Evaluate("short_answer", prompt, answer, []byte(`{"value":"int saja"}`), 2)
	if ok {
		t.Fatal("missing keyword must fail")
	}
}

func TestEvalShortAnswerWordBoundary(t *testing.T) {
	prompt := []byte(`{"question":"Sebutkan satu warna"}`)
	answer := []byte(`{"keywords":["merah"]}`)

	ok, _ := Evaluate("short_answer", prompt, answer, []byte(`{"value":"merah"}`), 1)
	if !ok {
		t.Fatal("expected exact keyword")
	}
	ok, _ = Evaluate("short_answer", prompt, answer, []byte(`{"value":"merahmuda"}`), 1)
	if ok {
		t.Fatal("substring must not match a whole word")
	}
}

func TestEvalUnknownKind(t *testing.T) {
	ok, pts := Evaluate("essay", nil, nil, nil, 10)
	if ok || pts != 0 {
		t.Fatal("unknown kind must be zero, not panic")
	}
}

func TestNormalizePunctuation(t *testing.T) {
	if normalize("Hello, World!") != "hello world" {
		t.Fatalf("normalize = %q", normalize("Hello, World!"))
	}
	if normalize("  Layla   ") != "layla" {
		t.Fatalf("normalize = %q", normalize("  Layla   "))
	}
}
