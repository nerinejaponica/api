// Package upload HANDS OUT SIGNED URLS SO THE CMS CAN SEND IMAGES STRAIGHT TO R2, THE API NEVER TOUCHES THE FILE
package upload

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/httpx"
	"github.com/nerinejaponica/api/internal/storage"
)

// ErrDisabled MEANS R2 IS NOT SET UP, SO NO URL CAN BE SIGNED
var ErrDisabled = errors.New("upload: storage is not configured")

// Signer SIGNS ONE UPLOAD, storage.Store IS THE REAL ONE
type Signer interface {
	PresignPut(ctx context.Context, in storage.PutInput) (storage.PutResult, error)
}

// SaveRequest IS THE FILE THE CLIENT WANTS TO UPLOAD, THE NAME OF THE FILE IS NOT SENT BECAUSE THE SERVER MAKES THE KEY
type SaveRequest struct {
	Kind        string `json:"kind"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

func (req *SaveRequest) Normalize() {
	req.Kind = strings.ToLower(strings.TrimSpace(req.Kind))
	req.ContentType = strings.ToLower(strings.TrimSpace(req.ContentType))
}

func (req SaveRequest) Validate() map[string]string {
	errs := map[string]string{}
	if _, ok := folders[req.Kind]; !ok {
		errs["kind"] = constant.MsgUploadKindInvalid
	}
	if _, ok := fileExtensions[req.ContentType]; !ok {
		errs["content_type"] = constant.MsgUploadTypeInvalid
	}
	if req.Size < 1 || req.Size > MaxSize {
		errs["size"] = fmt.Sprintf(constant.MsgUploadSizeFmt, MaxSize)
	}
	return errs
}

// Response TELLS THE CLIENT HOW TO UPLOAD AND WHERE THE FILE WILL BE READ
type Response struct {
	UploadURL string            `json:"upload_url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	PublicURL string            `json:"public_url"`
	Key       string            `json:"key"`
	ExpiresIn int               `json:"expires_in"`
}

// Service SIGNS THE UPLOADS, signer IS NIL WHEN R2 IS NOT SET UP
type Service struct {
	signer Signer
	now    func() time.Time
	newID  func() string
}

func NewService(signer Signer, now func() time.Time, newID func() string) Service {
	return Service{signer: signer, now: now, newID: newID}
}

// NewID MAKES A RANDOM NAME FOR A FILE, 128 BITS SO IT CANNOT BE GUESSED OR REPEATED
func NewID() string {
	buf := make([]byte, idBytes)
	// crypto/rand DOES NOT FAIL ON A SUPPORTED PLATFORM
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// Presign BUILDS THE KEY AND SIGNS A PUT FOR EXACTLY THIS TYPE AND SIZE
func (s Service) Presign(ctx context.Context, req SaveRequest) (Response, error) {
	// R2 IS NOT SET UP
	if s.signer == nil {
		return Response{}, ErrDisabled
	}
	// THE KEY IS <FOLDER>/<YEAR>/<RANDOM ID>.<EXTENSION>, NOTHING OF IT COMES FROM THE CLIENT
	key := fmt.Sprintf("%s/%d/%s.%s", folders[req.Kind], s.now().Year(), s.newID(), fileExtensions[req.ContentType])

	signed, err := s.signer.PresignPut(ctx, storage.PutInput{Key: key, ContentType: req.ContentType, Size: req.Size, TTL: URLTTL})
	if err != nil {
		return Response{}, fmt.Errorf("presign upload: %w", err)
	}
	return Response{
		UploadURL: signed.UploadURL,
		Method:    methodPut,
		Headers:   signed.Headers,
		PublicURL: signed.PublicURL,
		Key:       key,
		ExpiresIn: int(URLTTL.Seconds()),
	}, nil
}

// Handler SERVES THE ADMIN ENDPOINT
type Handler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return Handler{service: service}
}

func (h Handler) AdminRoutes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.post)
	return r
}

func (h Handler) post(w http.ResponseWriter, r *http.Request) {
	httpx.ServeCreate[SaveRequest](w, r, constant.MsgUploadInvalid, func(*SaveRequest) {}, h.service.Presign, func(SaveRequest) []httpx.ErrorRule {
		return []httpx.ErrorRule{{Err: ErrDisabled, Status: http.StatusServiceUnavailable, Code: constant.CodeStorageDisabled, Message: constant.MsgStorageDisabled}}
	})
}
