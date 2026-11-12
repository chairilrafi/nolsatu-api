package quiz

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Supported item kinds:
//   mcq           prompt {"question","options":[{"id","text"}]}  answer {"option_id"}
//   true_false    prompt {"statement"}                           answer {"value"}
//   fill          prompt {"segments":[{"type":"text","value"},{"type":"blank","id","hint"}]}
//                 answer {"blanks":{"b1":{"answers":["x","y"]}}}
//   short_answer  prompt {"question"}                            answer {"accepted":["x"]}

// Evaluate returns whether the answer is correct and how many points it earns.
// Unknown kinds are treated as incorrect rather than crashing the attempt.
func Evaluate(kind string, promptJSON, answerJSON, submitted []byte, points int32) (bool, float64) {
	switch kind {
	case "mcq":
		return evalMCQ(answerJSON, submitted, points)
	case "true_false":
		return evalTrueFalse(answerJSON, submitted, points)
	case "fill":
		return evalFill(promptJSON, answerJSON, submitted, points)
	case "short_answer":
		return evalShortAnswer(answerJSON, submitted, points)
	default:
		return false, 0
	}
}

type mcqAnswer struct {
	OptionID string `json:"option_id"`
}

func evalMCQ(answerJSON, submitted []byte, points int32) (bool, float64) {
	var want mcqAnswer
	var got mcqAnswer
	if json.Unmarshal(answerJSON, &want) != nil || json.Unmarshal(submitted, &got) != nil {
		return false, 0
	}
	if want.OptionID != "" && strings.EqualFold(strings.TrimSpace(want.OptionID), strings.TrimSpace(got.OptionID)) {
		return true, float64(points)
	}
	return false, 0
}

type trueFalseAnswer struct {
	Value *bool `json:"value"`
}

func evalTrueFalse(answerJSON, submitted []byte, points int32) (bool, float64) {
	var want trueFalseAnswer
	var got trueFalseAnswer
	if json.Unmarshal(answerJSON, &want) != nil || json.Unmarshal(submitted, &got) != nil {
		return false, 0
	}
	if want.Value == nil || got.Value == nil {
		return false, 0
	}
	if *want.Value == *got.Value {
		return true, float64(points)
	}
	return false, 0
}

type fillSegment struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	ID    string `json:"id"`
}

type fillPrompt struct {
	Segments []fillSegment `json:"segments"`
}

type fillBlank struct {
	Answers           []string `json:"answers"`
	CaseSensitive     bool     `json:"case_sensitive"`
	IgnorePunctuation *bool    `json:"ignore_punctuation"`
}

type fillAnswer struct {
	Blanks map[string]fillBlank `json:"blanks"`
}

type fillSubmitted struct {
	Blanks map[string]string `json:"blanks"`
}

func evalFill(promptJSON, answerJSON, submitted []byte, points int32) (bool, float64) {
	var prompt fillPrompt
	var want fillAnswer
	var got fillSubmitted
	if json.Unmarshal(promptJSON, &prompt) != nil || json.Unmarshal(answerJSON, &want) != nil {
		return false, 0
	}
	_ = json.Unmarshal(submitted, &got)

	blankIDs := make([]string, 0, len(want.Blanks))
	for _, seg := range prompt.Segments {
		if seg.Type == "blank" && seg.ID != "" {
			blankIDs = append(blankIDs, seg.ID)
		}
	}
	if len(blankIDs) == 0 {
		for id := range want.Blanks {
			blankIDs = append(blankIDs, id)
		}
	}
	if len(blankIDs) == 0 {
		return false, 0
	}

	correct := 0
	for _, id := range blankIDs {
		spec, ok := want.Blanks[id]
		if !ok {
			continue
		}
		ignorePunctuation := true
		if spec.IgnorePunctuation != nil {
			ignorePunctuation = *spec.IgnorePunctuation
		}
		value := got.Blanks[id]
		if matchesAny(value, spec.Answers, spec.CaseSensitive, ignorePunctuation) {
			correct++
		}
	}
	ratio := float64(correct) / float64(len(blankIDs))
	return correct == len(blankIDs), round2(ratio * float64(points))
}

type shortAnswer struct {
	Accepted []string `json:"accepted"`
	Keywords []string `json:"keywords"`
}

type shortSubmitted struct {
	Value string `json:"value"`
}

func evalShortAnswer(answerJSON, submitted []byte, points int32) (bool, float64) {
	var want shortAnswer
	var raw json.RawMessage
	if json.Unmarshal(answerJSON, &want) != nil || json.Unmarshal(submitted, &raw) != nil {
		return false, 0
	}
	value := extractText(raw)
	if strings.TrimSpace(value) == "" {
		return false, 0
	}

	if len(want.Keywords) > 0 {
		normalized := " " + normalize(value) + " "
		for _, keyword := range want.Keywords {
			if !strings.Contains(normalized, " "+normalize(keyword)+" ") {
				return false, 0
			}
		}
		return true, float64(points)
	}
	if matchesAny(value, want.Accepted, false, true) {
		return true, float64(points)
	}
	return false, 0
}

// extractText accepts either {"value":"..."} or a bare JSON string, so older
// clients keep working.
func extractText(raw json.RawMessage) string {
	var obj shortSubmitted
	if json.Unmarshal(raw, &obj) == nil && obj.Value != "" {
		return obj.Value
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return ""
}

func matchesAny(value string, accepted []string, caseSensitive, ignorePunctuation bool) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	for _, candidate := range accepted {
		if compareText(value, candidate, caseSensitive, ignorePunctuation) {
			return true
		}
	}
	return false
}

func compareText(a, b string, caseSensitive, ignorePunctuation bool) bool {
	if caseSensitive {
		if ignorePunctuation {
			return strings.TrimSpace(stripPunctuation(a)) == strings.TrimSpace(stripPunctuation(b))
		}
		return strings.TrimSpace(a) == strings.TrimSpace(b)
	}
	na, nb := normalize(a), normalize(b)
	if !ignorePunctuation {
		na, nb = strings.ToLower(strings.TrimSpace(a)), strings.ToLower(strings.TrimSpace(b))
	}
	return na == nb
}

// normalize lowercases, collapses whitespace and drops punctuation. It does not
// try to be clever about synonyms — the item author declares accepted answers.
func normalize(s string) string {
	s = strings.ToLower(stripPunctuation(s))
	return strings.Join(strings.Fields(s), " ")
}

func stripPunctuation(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '\t' || r == '\n':
			b.WriteRune(' ')
		default:
			// Non-ASCII letters (e.g. accented) are kept so answers stay intact.
			if r > 127 {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

func round2(v float64) float64 {
	rounded, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", v), 64)
	return rounded
}
