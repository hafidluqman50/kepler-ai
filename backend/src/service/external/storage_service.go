package external

// Owns: writing and deleting objects in an S3-compatible bucket with SigV4-signed requests.
// Does not own: deciding what may be uploaded (service/upload) or deleted (service/chat).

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

type StorageConfig struct {
    Endpoint string
    Region string
    Bucket string
    AccessKeyID string
    SecretAccessKey string
}

// Tier: per-process, safe for concurrent use.
type StorageService struct {
    config StorageConfig
    base *url.URL
    httpClient *http.Client
    now func() time.Time
}

var ErrStorageNotConfigured = errors.New("object storage is not configured")

func NewStorageService(storageConfig StorageConfig) (*StorageService, error) {
    if storageConfig.Endpoint == "" || storageConfig.Bucket == "" || storageConfig.AccessKeyID == "" || storageConfig.SecretAccessKey == "" {
        return nil, ErrStorageNotConfigured
    }

    if storageConfig.Region == "" {
        storageConfig.Region = "us-east-1"
    }

    parsedURL, err := url.Parse(strings.TrimRight(storageConfig.Endpoint, "/"))
    if err != nil || parsedURL.Host == "" || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") {
        return nil, fmt.Errorf("STORAGE_ENDPOINT is not a valid URL")
    }

    return &StorageService{config: storageConfig, base: parsedURL, httpClient: &http.Client{Timeout: 30 * time.Second}, now: time.Now}, nil
}

func (service *StorageService) PublicURL(key string) string {
    return service.base.String() + "/" + service.config.Bucket + "/" + escapePath(key)
}

func (service *StorageService) Put(ctx context.Context, key, contentType string, body []byte) (string, error) {
    target := service.PublicURL(key)
    request, err := http.NewRequestWithContext(ctx, http.MethodPut, target, bytes.NewReader(body))
    if err != nil {
        return "", err
    }

    request.ContentLength = int64(len(body))
    request.Header.Set("Content-Type", contentType)
    request.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
    SignV4(request, body, service.config.AccessKeyID, service.config.SecretAccessKey, service.config.Region, "s3", service.now().UTC())

    response, err := service.httpClient.Do(request)
    if err != nil {
        return "", fmt.Errorf("storage put: %w", err)
    }

    defer response.Body.Close()
    if response.StatusCode >= 300 {
        detail, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
        return "", fmt.Errorf("storage put: status %d: %s", response.StatusCode, strings.TrimSpace(string(detail)))
    }

    return target, nil
}

func (service *StorageService) Delete(ctx context.Context, objectURL string) error {
    bucketURL := service.PublicURL("")
    if !strings.HasPrefix(objectURL, bucketURL) || len(objectURL) == len(bucketURL) {
        return errors.New("storage delete: object is outside the bucket")
    }

    request, err := http.NewRequestWithContext(ctx, http.MethodDelete, objectURL, nil)
    if err != nil {
        return err
    }

    SignV4(request, nil, service.config.AccessKeyID, service.config.SecretAccessKey, service.config.Region, "s3", service.now().UTC())
    response, err := service.httpClient.Do(request)
    if err != nil {
        return fmt.Errorf("storage delete: %w", err)
    }

    defer response.Body.Close()
    if response.StatusCode >= 300 && response.StatusCode != http.StatusNotFound {
        detail, _ := io.ReadAll(io.LimitReader(response.Body, 1024))
        return fmt.Errorf("storage delete: status %d: %s", response.StatusCode, strings.TrimSpace(string(detail)))
    }

    return nil
}

func SignV4(request *http.Request, body []byte, accessKey, secretKey, region, service string, signedAt time.Time) {
    amzDate := signedAt.Format("20060102T150405Z")
    day := signedAt.Format("20060102")
    payloadHash := sha256Hex(body)
    request.Header.Set("X-Amz-Date", amzDate)
    request.Header.Set("X-Amz-Content-Sha256", payloadHash)

    headers := map[string]string{"host": request.URL.Host}
    for key, value := range request.Header {
        headers[strings.ToLower(key)] = strings.TrimSpace(strings.Join(value, ","))
    }

    names := make([]string, 0, len(headers))
    for key := range headers {
        names = append(names, key)
    }

    sort.Strings(names)
    var canonHeaders strings.Builder
    for _, name := range names {
        canonHeaders.WriteString(name + ":" + headers[name] + "\n")
    }

    signed := strings.Join(names, ";")

    canonical := strings.Join([]string{
        request.Method,
        escapePath(request.URL.Path),
        canonicalQuery(request.URL.Query()),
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
    signature := hex.EncodeToString(hmacSHA256(key, toSign))

    request.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+accessKey+"/"+scope+
        ", SignedHeaders="+signed+", Signature="+signature)
}

func canonicalQuery(values url.Values) string {
    keys := make([]string, 0, len(values))
    for key := range values {
        keys = append(keys, key)
    }

    sort.Strings(keys)
    var parts []string
    for _, key := range keys {
        values := append([]string(nil), values[key]...)
        sort.Strings(values)
        for _, value := range values {
            parts = append(parts, awsEscape(key)+"="+awsEscape(value))
        }
    }

    return strings.Join(parts, "&")
}

func escapePath(path string) string {
    segments := strings.Split(path, "/")
    for segmentIndex, segment := range segments {
        segments[segmentIndex] = awsEscape(segment)
    }

    return strings.Join(segments, "/")
}

func awsEscape(text string) string {
    var builder strings.Builder
    for index := 0; index < len(text); index++ {
        character := text[index]
        if ('A' <= character && character <= 'Z') || ('a' <= character && character <= 'z') || ('0' <= character && character <= '9') || character == '-' || character == '_' || character == '.' || character == '~' {
            builder.WriteByte(character)
        } else {
            fmt.Fprintf(&builder, "%%%02X", character)
        }
    }

    return builder.String()
}

func sha256Hex(payload []byte) string {
    headers := sha256.Sum256(payload)
    return hex.EncodeToString(headers[:])
}

func hmacSHA256(key []byte, payload string) []byte {
    mac := hmac.New(sha256.New, key)
    mac.Write([]byte(payload))
    return mac.Sum(nil)
}
