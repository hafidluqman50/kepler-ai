package external_test

import (
    "bytes"
    "context"
    "github.com/hafidluqman50/keplerai-backend/src/service/external"
    "io"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "time"
)

var (
    awsKey = "AKIAIOSFODNN7EXAMPLE"
    awsSecret = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"
    awsTime = time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
)

func sigOf(request *http.Request) string {
    argument := request.Header.Get("Authorization")
    return argument[strings.Index(argument, "Signature=")+len("Signature="):]
}

func TestSignV4_MatchesAWSGetExample(t *testing.T) {
    request, _ := http.NewRequest("GET", "https://examplebucket.s3.amazonaws.com/test.txt", nil)
    request.Header.Set("Range", "bytes=0-9")
    external.SignV4(request, nil, awsKey, awsSecret, "us-east-1", "s3", awsTime)
    if got := sigOf(request); got != "f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41" {
        t.Fatalf("expected the AWS example signature, got %s", got)
    }

    if !strings.Contains(request.Header.Get("Authorization"), "SignedHeaders=host;range;x-amz-content-sha256;x-amz-date") {
        t.Errorf("expected the example signed headers, got %s", request.Header.Get("Authorization"))
    }
}

func TestSignV4_MatchesAWSPutExample(t *testing.T) {
    body := []byte("Welcome to Amazon S3.")
    request, _ := http.NewRequest("PUT", "https://examplebucket.s3.amazonaws.com/test$file.text", bytes.NewReader(body))
    request.Header.Set("Date", "Fri, 24 May 2013 00:00:00 GMT")
    request.Header.Set("X-Amz-Storage-Class", "REDUCED_REDUNDANCY")
    external.SignV4(request, body, awsKey, awsSecret, "us-east-1", "s3", awsTime)
    if got := sigOf(request); got != "98ad721746da40c64f1a55b78f14c238d841ea1380cd77a1b5971af0ece108bd" {
        t.Fatalf("expected the AWS example signature, got %s", got)
    }
}

func TestStorageService_PutSendsPathStyleSignedRequest(t *testing.T) {
    var gotPath, gotType, gotAuth string
    var gotBody []byte
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        gotPath, gotType, gotAuth = request.URL.Path, request.Header.Get("Content-Type"), request.Header.Get("Authorization")
        gotBody, _ = io.ReadAll(request.Body)
    }))
    defer server.Close()
    storageService, err := external.NewStorageService(external.StorageConfig{
        Endpoint: server.URL, Region: "ap-southeast-1", Bucket: "kepler-media", AccessKeyID: "k", SecretAccessKey: "s",
    })

    if err != nil {
        t.Fatal(err)
    }

    url, err := storageService.Put(context.Background(), "u/1/avatar/abc.webp", "image/webp", []byte("img"))
    if err != nil {
        t.Fatal(err)
    }

    if gotPath != "/kepler-media/u/1/avatar/abc.webp" || url != server.URL+"/kepler-media/u/1/avatar/abc.webp" {
        t.Errorf("expected a path-style URL, got path %s url %s", gotPath, url)
    }

    if gotType != "image/webp" || string(gotBody) != "img" || !strings.Contains(gotAuth, "/ap-southeast-1/s3/aws4_request") {
        t.Errorf("expected type, body and a signature sent, got %s %q %s", gotType, gotBody, gotAuth)
    }

    if _, err := external.NewStorageService(external.StorageConfig{}); err != external.ErrStorageNotConfigured {
        t.Errorf("expected an empty config to be disabled, got %v", err)
    }
}

func TestStorageService_DeleteSignsAndStaysInsideTheBucket(t *testing.T) {
    var gotMethod, gotPath, gotAuth string
    server := httptest.NewServer(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
        gotMethod, gotPath, gotAuth = request.Method, request.URL.Path, request.Header.Get("Authorization")
        responseWriter.WriteHeader(http.StatusNoContent)
    }))
    defer server.Close()
    storageService, err := external.NewStorageService(external.StorageConfig{Endpoint: server.URL, Bucket: "kepler-media", AccessKeyID: "k", SecretAccessKey: "s"})
    if err != nil {
        t.Fatalf("expected a storage client, got %v", err)
    }

    for _, outside := range []string{server.URL + "/other/u/1/chat/a.webp", server.URL + "/kepler-media/", "https://evil.example/kepler-media/a.webp"} {
        if err := storageService.Delete(context.Background(), outside); err == nil || gotMethod != "" {
            t.Fatalf("expected %s refused without a request, got %v", outside, err)
        }
    }

    if err := storageService.Delete(context.Background(), storageService.PublicURL("u/1/chat/a.webp")); err != nil {
        t.Fatalf("expected the object deleted, got %v", err)
    }

    if gotMethod != http.MethodDelete || gotPath != "/kepler-media/u/1/chat/a.webp" || !strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256") {
        t.Fatalf("expected a signed DELETE, got %s %s %s", gotMethod, gotPath, gotAuth)
    }
}
