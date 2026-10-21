package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteJSONEnvelope(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteJSON(rec, http.StatusOK, map[string]string{"status": "up"}, nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var env Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !env.Success || env.Code != 200 {
		t.Fatalf("unexpected envelope: %+v", env)
	}
}

func TestWriteErrorStatusMapping(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{BadRequest("x"), http.StatusBadRequest},
		{Unauthorized("x"), http.StatusUnauthorized},
		{Forbidden("x"), http.StatusForbidden},
		{NotFound("x"), http.StatusNotFound},
		{Conflict("x"), http.StatusConflict},
		{TooManyRequests("x"), http.StatusTooManyRequests},
		{Internal("x"), http.StatusInternalServerError},
		{errors.New("plain"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		WriteError(rec, c.err)
		if rec.Code != c.want {
			t.Errorf("StatusOf(%v) = %d, want %d", c.err, rec.Code, c.want)
		}
	}
}

func TestParsePageLimitClamps(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/?page=0&limit=999", nil)
	page, limit := ParsePageLimit(req, 20)
	if page != 1 {
		t.Errorf("page = %d, want 1", page)
	}
	if limit != 100 {
		t.Errorf("limit = %d, want 100 (capped)", limit)
	}
}
