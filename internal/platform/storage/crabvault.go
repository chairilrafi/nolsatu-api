// Package storage wraps the Crabvault object-storage gateway (S3-compatible).
package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultBucket is the Crabvault bucket used by NolSatu when none is specified.
const DefaultBucket = "nolsatu"

// ErrNotConfigured is returned when no Crabvault credentials are set.
var ErrNotConfigured = errors.New("storage: crabvault not configured")

// Crabvault is a thin HTTP client for the gateway's upload/delete API.
type Crabvault struct {
	base   string
	apiKey string
	bucket string
	http   *http.Client
}

// New builds a Crabvault client. A zero/empty base disables it.
func New(base, apiKey string) *Crabvault {
	return NewWithBucket(base, apiKey, DefaultBucket)
}

// NewWithBucket builds a Crabvault client with an explicit default bucket.
func NewWithBucket(base, apiKey, bucket string) *Crabvault {
	if strings.TrimSpace(bucket) == "" {
		bucket = DefaultBucket
	}
	return &Crabvault{
		base:   strings.TrimRight(strings.TrimSpace(base), "/"),
		apiKey: strings.TrimSpace(apiKey),
		bucket: bucket,
		http:   &http.Client{Timeout: 15 * time.Second},
	}
}

// Enabled reports whether the client can be used.
func (c *Crabvault) Enabled() bool {
	return c != nil && c.base != "" && c.apiKey != ""
}

// Bucket returns the configured default bucket.
func (c *Crabvault) Bucket() string { return c.bucket }

// UploadResult mirrors the gateway's 201 response.
type UploadResult struct {
	URL         string `json:"url"`
	Size        int    `json:"size"`
	ContentType string `json:"contentType"`
	ETag        string `json:"etag"`
	Compressed  bool   `json:"compressed"`
}

// Upload stores raw bytes under {bucket}/{path} and returns the public URL.
// Path segments must be snake_case as enforced by the gateway.
func (c *Crabvault) Upload(ctx context.Context, bucket, path, contentType string, data []byte) (*UploadResult, error) {
	if !c.Enabled() {
		return nil, ErrNotConfigured
	}
	if bucket == "" {
		bucket = c.bucket
	}
	endpoint := fmt.Sprintf("%s/v1/buckets/%s/objects/%s", c.base, url.PathEscape(bucket), escapePath(path))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", c.apiKey)
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("storage: upload failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var out UploadResult
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UploadDefault stores raw bytes under the default bucket.
func (c *Crabvault) UploadDefault(ctx context.Context, path, contentType string, data []byte) (*UploadResult, error) {
	return c.Upload(ctx, c.bucket, path, contentType, data)
}

// Delete removes an object. Best-effort (204 on success).
func (c *Crabvault) Delete(ctx context.Context, bucket, path string) error {
	if !c.Enabled() {
		return ErrNotConfigured
	}
	if bucket == "" {
		bucket = c.bucket
	}
	endpoint := fmt.Sprintf("%s/v1/buckets/%s/objects/%s", c.base, url.PathEscape(bucket), escapePath(path))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-API-Key", c.apiKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("storage: delete failed (%d)", resp.StatusCode)
	}
	return nil
}

// escapePath keeps slashes but escapes each segment.
func escapePath(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

// Object is a downloaded object body plus metadata.
type Object struct {
	Body        []byte
	ContentType string
}

// Download fetches an object's bytes from the gateway. The caller must enforce
// size limits on the returned body.
func (c *Crabvault) Download(ctx context.Context, bucket, path string) (*Object, error) {
	if !c.Enabled() {
		return nil, ErrNotConfigured
	}
	if bucket == "" {
		bucket = c.bucket
	}
	endpoint := fmt.Sprintf("%s/v1/buckets/%s/objects/%s", c.base, url.PathEscape(bucket), escapePath(path))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", c.apiKey)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("storage: download failed (%d)", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if err != nil {
		return nil, err
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	return &Object{Body: body, ContentType: ct}, nil
}

// DownloadDefault downloads an object from the default bucket.
func (c *Crabvault) DownloadDefault(ctx context.Context, path string) (*Object, error) {
	return c.Download(ctx, c.bucket, path)
}
