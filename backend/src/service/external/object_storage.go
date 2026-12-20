package external

// Owns: writing objects to an S3-compatible bucket (Neon Object Storage),
// with a minimal AWS Signature V4 signer for PUT.
// Does not own: deciding what may be uploaded (service/upload).

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// StorageConfig comes from server env (STORAGE_*), never from users.
type StorageConfig struct {
	Endpoint        string // https://br-xxx.storage.c-5.ap-southeast-1.aws.neon.tech
	Region          string // ap-southeast-1
	Bucket          string // kepler-media (public_read)
	AccessKeyID     string
	SecretAccessKey string
}

// ObjectStorage is safe for concurrent use; it holds no per-request state.
type ObjectStorage struct {
	cfg  StorageConfig
	base *url.URL
	http *http.Client
	now  func() time.Time
}

var ErrStorageNotConfigured = errors.New("object storage is not configured")

func NewObjectStorage(cfg StorageConfig) (*ObjectStorage, error) {
	if cfg.Endpoint == "" || cfg.Bucket == "" || cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return nil, ErrStorageNotConfigured
	}
	if cfg.Region == "" {
		cfg.Region = "us-east-1"
	}
	u, err := url.Parse(strings.TrimRight(cfg.Endpoint, "/"))
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("STORAGE_ENDPOINT is not a valid URL")
	}
	return &ObjectStorage{cfg: cfg, base: u, http: &http.Client{Timeout: 30 * time.Second}, now: time.Now}, nil
}

// PublicURL is where a public_read bucket serves the object (path-style).
func (s *ObjectStorage) PublicURL(key string) string {
	return s.base.String() + "/" + s.cfg.Bucket + "/" + escapePath(key)
}

// Put uploads body under key and returns its public URL.
func (s *ObjectStorage) Put(ctx context.Context, key, contentType string, body []byte) (string, error) {
	target := s.PublicURL(key)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.ContentLength = int64(len(body))
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
	SignV4(req, body, s.cfg.AccessKeyID, s.cfg.SecretAccessKey, s.cfg.Region, "s3", s.now().UTC())

	resp, err := s.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("storage put: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("storage put: status %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	return target, nil
}

// SignV4 adds AWS Signature Version 4 headers (Authorization,
// X-Amz-Date, X-Amz-Content-Sha256) to req. Every header already set on
// req, plus Host, is signed.
func SignV4(req *http.Request, body []byte, accessKey, secretKey, region, service string, t time.Time) {
	amzDate := t.Format("20060102T150405Z")
	day := t.Format("20060102")
	payloadHash := sha256Hex(body)
	req.Header.Set("X-Amz-Date", amzDate)
	req.Header.Set("X-Amz-Content-Sha256", payloadHash)

	headers := map[string]string{"host": req.URL.Host}
	for k, v := range req.Header {
		headers[strings.ToLower(k)] = strings.TrimSpace(strings.Join(v, ","))
	}
	names := make([]string, 0, len(headers))
	for k := range headers {
		names = append(names, k)
	}
	sort.Strings(names)
	var canonHeaders strings.Builder
	for _, k := range names {
		canonHeaders.WriteString(k + ":" + headers[k] + "\n")
	}
	signed := strings.Join(names, ";")

	canonical := strings.Join([]string{
		req.Method,
		escapePath(req.URL.Path),
		canonicalQuery(req.URL.Query()),
		canonHeaders.String(),
		signed,
		payloadHash,
	}, "\n")

	scope := day + "/" + region + "/" + service + "/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + sha256Hex([]byte(canonical))

	key := hmacSHA256([]byte("AWS4"+secretKey), day)
	key = hmacSHA256(key, region)
	key = hmacSHA256(key, service)
	key = hmacSHA256(key, "aws4_request")
	sig := hex.EncodeToString(hmacSHA256(key, toSign))

	req.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+accessKey+"/"+scope+
		", SignedHeaders="+signed+", Signature="+sig)
}

func canonicalQuery(q url.Values) string {
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		vals := append([]string(nil), q[k]...)
		sort.Strings(vals)
		for _, v := range vals {
			parts = append(parts, awsEscape(k)+"="+awsEscape(v))
		}
	}
	return strings.Join(parts, "&")
}

// escapePath encodes each segment as S3 expects (RFC 3986 unreserved kept).
func escapePath(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = awsEscape(s)
	}
	return strings.Join(segs, "/")
}

func awsEscape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if ('A' <= c && c <= 'Z') || ('a' <= c && c <= 'z') || ('0' <= c && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}
