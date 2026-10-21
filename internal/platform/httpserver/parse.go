package httpserver

import (
	"net/http"
	"strconv"
)

// ParseIntQuery parses an int query param. Returns fallback when empty/invalid.
func ParseIntQuery(r *http.Request, key string, fallback int) int {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

// ParsePageLimit normalises page/limit params (min 1, limit capped at 100).
func ParsePageLimit(r *http.Request, defLimit int) (page, limit int) {
	if defLimit <= 0 {
		defLimit = 20
	}
	page = ParseIntQuery(r, "page", 1)
	limit = ParseIntQuery(r, "limit", defLimit)
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defLimit
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}
