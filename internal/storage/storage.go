package storage

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nerinejaponica/api/internal/config"
)

// R2Region IS THE ONLY REGION NAME R2 ACCEPTS
const R2Region = "auto"

// PutInput DESCRIBES THE ONE FILE A CLIENT MAY UPLOAD WITH A SIGNED URL
type PutInput struct {
	Key         string
	ContentType string
	Size        int64
	TTL         time.Duration
}

// PutResult IS WHAT THE CLIENT NEEDS TO UPLOAD THE FILE
type PutResult struct {
	UploadURL string
	// Headers MUST BE SENT WITH THE PUT, THEY ARE PART OF THE SIGNATURE
	Headers   map[string]string
	PublicURL string
}

// Store SIGNS UPLOAD URLS FOR ONE R2 BUCKET
type Store struct {
	presign       *s3.PresignClient
	bucket        string
	publicBaseURL string
}

// New BUILDS A STORE FROM THE R2 SETTINGS, NOTHING IS SENT TO R2 YET
func New(cfg config.Storage) *Store {
	// POINT THE S3 CLIENT AT THE R2 ENDPOINT OF THE ACCOUNT
	client := s3.New(s3.Options{
		Region:       R2Region,
		UsePathStyle: true,
		BaseEndpoint: aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", cfg.AccountID)),
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		// R2 DOES NOT SUPPORT THE CHECKSUM HEADERS THE SDK ADDS BY DEFAULT
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
	})
	return &Store{presign: s3.NewPresignClient(client), bucket: cfg.Bucket, publicBaseURL: cfg.PublicBaseURL}
}

// PresignPut RETURNS A URL THAT ACCEPTS ONE PUT OF THIS KEY, TYPE AND SIZE, AND NOTHING ELSE
func (s *Store) PresignPut(ctx context.Context, in PutInput) (PutResult, error) {
	// SIGN THE TYPE AND THE SIZE SO R2 REJECTS A DIFFERENT FILE
	signed, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(in.Key),
		ContentType:   aws.String(in.ContentType),
		ContentLength: aws.Int64(in.Size),
	}, s3.WithPresignExpires(in.TTL))
	if err != nil {
		return PutResult{}, fmt.Errorf("storage: gagal menandatangani URL upload: %w", err)
	}
	// TELL THE CLIENT WHICH HEADERS TO SEND, HOST IS ADDED BY THE HTTP CLIENT ITSELF
	return PutResult{UploadURL: signed.URL, Headers: sendHeaders(signed.SignedHeader), PublicURL: s.PublicURL(in.Key)}, nil
}

// PublicURL IS WHERE A FILE CAN BE READ ONCE IT IS UPLOADED
func (s *Store) PublicURL(key string) string {
	return s.publicBaseURL + "/" + strings.TrimLeft(key, "/")
}

func sendHeaders(signed http.Header) map[string]string {
	// KEEP ONLY HEADERS THE CLIENT HAS TO SET, THE CLIENT FILLS HOST AND CONTENT-LENGTH ITSELF
	out := make(map[string]string, len(signed))
	for name, values := range signed {
		lower := strings.ToLower(name)
		if lower == "host" || lower == "content-length" || len(values) == 0 {
			continue
		}
		out[name] = values[0]
	}
	return out
}
