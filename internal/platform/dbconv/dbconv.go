// Package dbconv menyediakan konversi aman antara tipe Go dan pgtype
// (digunakan semua modul — menghindari duplikasi helper per module).
package dbconv

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// --- pgtype -> Go ---

func UUID(v pgtype.UUID) string {
	if !v.Valid {
		return ""
	}
	return v.String()
}

func UUIDPtr(v pgtype.UUID) *string {
	if !v.Valid {
		return nil
	}
	s := UUID(v)
	return &s
}

func Text(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func Float8(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}

func Int4(v pgtype.Int4) *int32 {
	if !v.Valid {
		return nil
	}
	n := v.Int32
	return &n
}

func Int4Val(v pgtype.Int4) int32 {
	if !v.Valid {
		return 0
	}
	return v.Int32
}

func Timestamptz(v pgtype.Timestamptz) time.Time {
	return v.Time
}

func TimePtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func Bool(v pgtype.Bool) *bool {
	if !v.Valid {
		return nil
	}
	b := v.Bool
	return &b
}

func BoolVal(v bool) bool { return v }

// JSON decodes a raw JSONB byte slice into any (nil when empty/invalid).
func JSON(raw []byte) any {
	if len(raw) == 0 {
		return nil
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

// --- Go -> pgtype ---

func ToUUID(s string) pgtype.UUID {
	var u pgtype.UUID
	_ = u.Scan(s)
	return u
}

func NullableUUID(p *string) pgtype.UUID {
	if p == nil {
		return pgtype.UUID{}
	}
	return ToUUID(*p)
}

func ToText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func ToTextVal(s string) pgtype.Text {
	return pgtype.Text{String: s, Valid: true}
}

func ToFloat8(v *float64) pgtype.Float8 {
	if v == nil {
		return pgtype.Float8{}
	}
	return pgtype.Float8{Float64: *v, Valid: true}
}

func ToInt4(v *int32) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *v, Valid: true}
}

func ToBool(v *bool) pgtype.Bool {
	if v == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *v, Valid: true}
}

func ToTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func NullableTS(s *string) pgtype.Timestamptz {
	if s == nil || *s == "" {
		return pgtype.Timestamptz{}
	}
	t, err := time.Parse(time.RFC3339, *s)
	if err != nil {
		return pgtype.Timestamptz{}
	}
	return ToTimestamptz(t)
}

func Now() pgtype.Timestamptz {
	return ToTimestamptz(time.Now())
}

// JSONBytes encodes any value to JSONB bytes (nil-safe, returns empty on error).
func JSONBytes(v any) []byte {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

// TextOrEmpty returns the string value of a nullable text, or "".
func TextOrEmpty(v pgtype.Text) string {
	if !v.Valid {
		return ""
	}
	return v.String
}

// NumericFloat converts a numeric column to float64 (0 when NULL/invalid).
func NumericFloat(v pgtype.Numeric) float64 {
	if !v.Valid {
		return 0
	}
	f, err := v.Float64Value()
	if err != nil || !f.Valid {
		return 0
	}
	return f.Float64
}

// ToNumeric converts float64 to pgtype.Numeric with 2 decimal places.
func ToNumeric(v float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.Scan(strconv.FormatFloat(v, 'f', 2, 64))
	return n
}
