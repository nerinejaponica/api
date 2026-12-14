package storage_test

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/nerinejaponica/api/internal/config"
	"github.com/nerinejaponica/api/internal/storage"
)

func newStore() *storage.Store {
	return storage.New(config.Storage{
		AccountID:       "account",
		AccessKeyID:     "key-id",
		SecretAccessKey: strings.Repeat("k", 40),
		Bucket:          "bucket",
		PublicBaseURL:   "https://cdn.example.com",
	})
}

func presign(t *testing.T) (storage.PutResult, *url.URL) {
	t.Helper()
	result, err := newStore().PresignPut(context.Background(), storage.PutInput{
		Key:         "songs/2026/cover.png",
		ContentType: "image/png",
		Size:        1234,
		TTL:         5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	parsed, err := url.Parse(result.UploadURL)
	if err != nil {
		t.Fatalf("upload url %q does not parse: %v", result.UploadURL, err)
	}
	return result, parsed
}

func TestPresignPut_PointsAtTheBucketKeyOnR2(t *testing.T) {
	_, parsed := presign(t)

	if parsed.Scheme != "https" || parsed.Host != "account.r2.cloudflarestorage.com" || parsed.Path != "/bucket/songs/2026/cover.png" {
		t.Errorf("url = %s, want https://account.r2.cloudflarestorage.com/bucket/songs/2026/cover.png", parsed)
	}
}

func TestPresignPut_ExpiresAfterTheTTL(t *testing.T) {
	_, parsed := presign(t)

	if got := parsed.Query().Get("X-Amz-Expires"); got != "300" {
		t.Errorf("X-Amz-Expires = %q, want %q", got, "300")
	}
}

func TestPresignPut_UsesTheAutoRegionAndTheKeyID(t *testing.T) {
	_, parsed := presign(t)

	if got := parsed.Query().Get("X-Amz-Credential"); !strings.HasPrefix(got, "key-id/") || !strings.HasSuffix(got, "/auto/s3/aws4_request") {
		t.Errorf("X-Amz-Credential = %q, want key-id/<date>/auto/s3/aws4_request", got)
	}
}

func TestPresignPut_SignsTypeAndSize(t *testing.T) {
	_, parsed := presign(t)

	signed := parsed.Query().Get("X-Amz-SignedHeaders")

	if signed != "content-length;content-type;host" {
		t.Errorf("X-Amz-SignedHeaders = %q, want %q", signed, "content-length;content-type;host")
	}
}

func TestPresignPut_AsksTheClientForTheContentTypeOnly(t *testing.T) {
	result, _ := presign(t)

	if len(result.Headers) != 1 || result.Headers["Content-Type"] != "image/png" {
		t.Errorf("headers = %v, want only Content-Type: image/png", result.Headers)
	}
}

func TestPresignPut_ReturnsThePublicURL(t *testing.T) {
	result, _ := presign(t)

	if result.PublicURL != "https://cdn.example.com/songs/2026/cover.png" {
		t.Errorf("public url = %q, want %q", result.PublicURL, "https://cdn.example.com/songs/2026/cover.png")
	}
}

func TestPresignPut_SignatureChangesWithTheSize(t *testing.T) {
	store := newStore()
	input := storage.PutInput{Key: "a.png", ContentType: "image/png", Size: 10, TTL: time.Minute}
	small, err := store.PresignPut(context.Background(), input)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	input.Size = 20
	large, err := store.PresignPut(context.Background(), input)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}

	smallURL, _ := url.Parse(small.UploadURL)
	largeURL, _ := url.Parse(large.UploadURL)

	if smallURL.Query().Get("X-Amz-Signature") == largeURL.Query().Get("X-Amz-Signature") {
		t.Error("signature is the same for two sizes, want the size to be part of the signature")
	}
}

func TestPresignPut_RejectsAnEmptyKey(t *testing.T) {
	_, err := newStore().PresignPut(context.Background(), storage.PutInput{ContentType: "image/png", Size: 1, TTL: time.Minute})

	if err == nil {
		t.Error("err = nil, want an error for an empty key")
	}
}

func TestPublicURL_JoinsBaseAndKeyWithOneSlash(t *testing.T) {
	store := newStore()

	if got := store.PublicURL("/posts/a.webp"); got != "https://cdn.example.com/posts/a.webp" {
		t.Errorf("public url = %q, want %q", got, "https://cdn.example.com/posts/a.webp")
	}
}
