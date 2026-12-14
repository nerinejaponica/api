package upload_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/storage"
	"github.com/nerinejaponica/api/internal/upload"
	"github.com/nerinejaponica/api/test/fixture"
)

type fakeSigner struct {
	got storage.PutInput
	err error
}

func (f *fakeSigner) PresignPut(_ context.Context, in storage.PutInput) (storage.PutResult, error) {
	f.got = in
	if f.err != nil {
		return storage.PutResult{}, f.err
	}
	return storage.PutResult{
		UploadURL: "https://signed.example/" + in.Key,
		Headers:   map[string]string{"Content-Type": in.ContentType},
		PublicURL: "https://cdn.example.com/" + in.Key,
	}, nil
}

func fixedNow() time.Time { return time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC) }

func fixedID() string { return "abc123" }

func newHandler(signer upload.Signer) upload.Handler {
	return upload.NewHandler(upload.NewService(signer, fixedNow, fixedID))
}

func TestPresign_BuildsKeyFromFolderYearIDAndExtension(t *testing.T) {
	signer := &fakeSigner{}
	service := upload.NewService(signer, fixedNow, fixedID)

	res, err := service.Presign(context.Background(), upload.SaveRequest{Kind: "song", ContentType: "image/png", Size: 100})

	if err != nil || res.Key != "songs/2026/abc123.png" {
		t.Errorf("key = %q, err = %v, want songs/2026/abc123.png", res.Key, err)
	}
}

func TestPresign_UsesOneFolderPerKind(t *testing.T) {
	service := upload.NewService(&fakeSigner{}, fixedNow, fixedID)
	want := map[string]string{"song": "songs/", "literature": "literature/", "post": "posts/"}

	for kind, prefix := range want {
		res, err := service.Presign(context.Background(), upload.SaveRequest{Kind: kind, ContentType: "image/webp", Size: 1})
		if err != nil || res.Key[:len(prefix)] != prefix {
			t.Errorf("kind %s: key = %q, err = %v, want prefix %q", kind, res.Key, err, prefix)
		}
	}
}

func TestPresign_UsesOneExtensionPerType(t *testing.T) {
	service := upload.NewService(&fakeSigner{}, fixedNow, fixedID)
	want := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}

	for contentType, extension := range want {
		res, err := service.Presign(context.Background(), upload.SaveRequest{Kind: "post", ContentType: contentType, Size: 1})
		if err != nil || res.Key[len(res.Key)-len(extension):] != extension {
			t.Errorf("type %s: key = %q, err = %v, want extension %q", contentType, res.Key, err, extension)
		}
	}
}

func TestPresign_SignsTheRequestedTypeSizeAndTTL(t *testing.T) {
	signer := &fakeSigner{}
	service := upload.NewService(signer, fixedNow, fixedID)

	_, err := service.Presign(context.Background(), upload.SaveRequest{Kind: "song", ContentType: "image/jpeg", Size: 4242})

	want := storage.PutInput{Key: "songs/2026/abc123.jpg", ContentType: "image/jpeg", Size: 4242, TTL: upload.URLTTL}
	if err != nil || signer.got != want {
		t.Errorf("signed = %+v, err = %v, want %+v", signer.got, err, want)
	}
}

func TestPresign_ReturnsWhatTheClientNeeds(t *testing.T) {
	service := upload.NewService(&fakeSigner{}, fixedNow, fixedID)

	res, err := service.Presign(context.Background(), upload.SaveRequest{Kind: "song", ContentType: "image/png", Size: 1})

	if err != nil || res.Method != "PUT" || res.ExpiresIn != 300 || res.Headers["Content-Type"] != "image/png" ||
		res.UploadURL != "https://signed.example/songs/2026/abc123.png" || res.PublicURL != "https://cdn.example.com/songs/2026/abc123.png" {
		t.Errorf("res = %+v, err = %v, want the signed values", res, err)
	}
}

func TestPresign_WithoutSignerIsDisabled(t *testing.T) {
	service := upload.NewService(nil, fixedNow, fixedID)

	_, err := service.Presign(context.Background(), upload.SaveRequest{Kind: "song", ContentType: "image/png", Size: 1})

	if !errors.Is(err, upload.ErrDisabled) {
		t.Errorf("err = %v, want ErrDisabled", err)
	}
}

func TestPresign_WrapsSignerError(t *testing.T) {
	boom := errors.New("boom")
	service := upload.NewService(&fakeSigner{err: boom}, fixedNow, fixedID)

	_, err := service.Presign(context.Background(), upload.SaveRequest{Kind: "song", ContentType: "image/png", Size: 1})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want the signer error wrapped", err)
	}
}

func TestNewID_IsRandomHex(t *testing.T) {
	first, second := upload.NewID(), upload.NewID()

	if len(first) != 32 || first == second {
		t.Errorf("ids = %q, %q, want two different 32 character ids", first, second)
	}
}

func TestHandlerPost_ReturnsSignedUpload(t *testing.T) {
	h := newHandler(&fakeSigner{})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"kind":"song","content_type":"image/png","size":1234}`)

	body := fixture.Decode[upload.Response](t, rec)
	if rec.Code != http.StatusCreated || body.Key != "songs/2026/abc123.png" || body.Method != "PUT" || body.ExpiresIn != 300 {
		t.Errorf("status = %d, body = %+v, want 201 with the signed upload", rec.Code, body)
	}
}

func TestHandlerPost_NormalizesKindAndContentType(t *testing.T) {
	h := newHandler(&fakeSigner{})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"kind":" Post ","content_type":" IMAGE/WEBP ","size":1}`)

	if rec.Code != http.StatusCreated || fixture.Decode[upload.Response](t, rec).Key != "posts/2026/abc123.webp" {
		t.Errorf("status = %d, body = %s, want 201 with a posts key", rec.Code, rec.Body.String())
	}
}

func TestHandlerPost_AcceptsTheLargestSize(t *testing.T) {
	h := newHandler(&fakeSigner{})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"kind":"song","content_type":"image/png","size":5242880}`)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201 for exactly 5 MB", rec.Code)
	}
}

func TestHandlerPost_RejectsInvalidFields(t *testing.T) {
	h := newHandler(&fakeSigner{})
	cases := map[string]string{
		"kind":         `{"kind":"album","content_type":"image/png","size":1}`,
		"content_type": `{"kind":"song","content_type":"image/gif","size":1}`,
		"size":         `{"kind":"song","content_type":"image/png","size":0}`,
	}

	for field, body := range cases {
		rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", body)
		got := fixture.DecodeError(t, rec)
		if rec.Code != http.StatusUnprocessableEntity || got.Error.Code != constant.CodeValidationFailed || got.Error.Details[field] == "" {
			t.Errorf("%s: status = %d, error = %+v, want 422 with details.%s", field, rec.Code, got.Error, field)
		}
	}
}

func TestHandlerPost_RejectsSizeOverTheLimit(t *testing.T) {
	h := newHandler(&fakeSigner{})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"kind":"song","content_type":"image/png","size":5242881}`)

	if rec.Code != http.StatusUnprocessableEntity || fixture.DecodeError(t, rec).Error.Details["size"] == "" {
		t.Errorf("status = %d, body = %s, want 422 with details.size", rec.Code, rec.Body.String())
	}
}

func TestHandlerPost_RejectsNegativeSize(t *testing.T) {
	h := newHandler(&fakeSigner{})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"kind":"song","content_type":"image/png","size":-5}`)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("status = %d, want 422", rec.Code)
	}
}

func TestHandlerPost_ReportsEveryInvalidFieldAtOnce(t *testing.T) {
	h := newHandler(&fakeSigner{})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{}`)

	details := fixture.DecodeError(t, rec).Error.Details
	if rec.Code != http.StatusUnprocessableEntity || len(details) != 3 {
		t.Errorf("status = %d, details = %v, want 422 with three fields", rec.Code, details)
	}
}

func TestHandlerPost_RejectsUnknownField(t *testing.T) {
	h := newHandler(&fakeSigner{})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"kind":"song","content_type":"image/png","size":1,"filename":"../../x.png"}`)

	if rec.Code != http.StatusBadRequest || fixture.DecodeError(t, rec).Error.Code != constant.CodeInvalidJSON {
		t.Errorf("status = %d, want 400 invalid_json", rec.Code)
	}
}

func TestHandlerPost_WithoutStorageIs503(t *testing.T) {
	h := newHandler(nil)

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"kind":"song","content_type":"image/png","size":1}`)

	if rec.Code != http.StatusServiceUnavailable || fixture.DecodeError(t, rec).Error.Code != constant.CodeStorageDisabled {
		t.Errorf("status = %d, want 503 storage_disabled", rec.Code)
	}
}

func TestHandlerPost_SignerErrorIs500(t *testing.T) {
	h := newHandler(&fakeSigner{err: errors.New("boom")})

	rec := fixture.Send(h.AdminRoutes(), http.MethodPost, "/", `{"kind":"song","content_type":"image/png","size":1}`)

	if rec.Code != http.StatusInternalServerError || fixture.DecodeError(t, rec).Error.Code != constant.CodeInternalError {
		t.Errorf("status = %d, want 500 internal_error", rec.Code)
	}
}
