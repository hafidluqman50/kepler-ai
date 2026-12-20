package external_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hafidluqman50/keplerai-backend/src/service/external"
)

// Vectors from the AWS S3 Signature V4 documentation
// ("Signature Calculations for the Authorization Header", examples).
var (
	awsKey    = "AKIAIOSFODNN7EXAMPLE"
	awsSecret = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
	awsTime   = time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
)

func sigOf(r *http.Request) string {
	a := r.Header.Get("Authorization")
	return a[strings.Index(a, "Signature=")+len("Signature="):]
}

func TestSignV4MatchesAWSGetExample(t *testing.T) {
	req, _ := http.NewRequest("GET", "https://examplebucket.s3.amazonaws.com/test.txt", nil)
	req.Header.Set("Range", "bytes=0-9")
	external.SignV4(req, nil, awsKey, awsSecret, "us-east-1", "s3", awsTime)
	if got := sigOf(req); got != "f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41" {
		t.Fatalf("signature %s", got)
	}
	if !strings.Contains(req.Header.Get("Authorization"), "SignedHeaders=host;range;x-amz-content-sha256;x-amz-date") {
		t.Errorf("signed headers: %s", req.Header.Get("Authorization"))
	}
}

func TestSignV4MatchesAWSPutExample(t *testing.T) {
	body := []byte("Welcome to Amazon S3.")
	req, _ := http.NewRequest("PUT", "https://examplebucket.s3.amazonaws.com/test$file.text", bytes.NewReader(body))
	req.Header.Set("Date", "Fri, 24 May 2013 00:00:00 GMT")
	req.Header.Set("X-Amz-Storage-Class", "REDUCED_REDUNDANCY")
	external.SignV4(req, body, awsKey, awsSecret, "us-east-1", "s3", awsTime)
	if got := sigOf(req); got != "98ad721746da40c64f1a55b78f14c238d841ea1380cd77a1b5971af0ece108bd" {
		t.Fatalf("signature %s", got)
	}
}

func TestPutSendsPathStyleSignedRequest(t *testing.T) {
	var gotPath, gotType, gotAuth string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotType, gotAuth = r.URL.Path, r.Header.Get("Content-Type"), r.Header.Get("Authorization")
		gotBody, _ = io.ReadAll(r.Body)
	}))
	defer srv.Close()
	st, err := external.NewObjectStorage(external.StorageConfig{
		Endpoint: srv.URL, Region: "ap-southeast-1", Bucket: "kepler-media", AccessKeyID: "k", SecretAccessKey: "s",
	})
	if err != nil {
		t.Fatal(err)
	}
	url, err := st.Put(context.Background(), "u/1/avatar/abc.webp", "image/webp", []byte("img"))
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/kepler-media/u/1/avatar/abc.webp" || url != srv.URL+"/kepler-media/u/1/avatar/abc.webp" {
		t.Errorf("path %s url %s", gotPath, url)
	}
	if gotType != "image/webp" || string(gotBody) != "img" || !strings.Contains(gotAuth, "/ap-southeast-1/s3/aws4_request") {
		t.Errorf("type %s body %q auth %s", gotType, gotBody, gotAuth)
	}
	if _, err := external.NewObjectStorage(external.StorageConfig{}); err != external.ErrStorageNotConfigured {
		t.Errorf("empty config: %v", err)
	}
}
