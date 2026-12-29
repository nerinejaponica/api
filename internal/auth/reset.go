package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nerinejaponica/api/internal/constant"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/mail"
)

var (
	ErrResetLinkInvalid = errors.New(constant.MsgResetLinkInvalid)
	ErrMailDisabled     = errors.New(constant.MsgMailDisabled)
)

// ResetStore IS THE PART OF THE DATABASE THAT THE PASSWORD RESET USES
type ResetStore interface {
	GetAdminByEmail(ctx context.Context, email string) (db.AdminUser, error)
	SavePasswordResetToken(ctx context.Context, arg db.SavePasswordResetTokenParams) (int64, error)
	ResetAdminPassword(ctx context.Context, arg db.ResetAdminPasswordParams) (string, error)
	DeleteLoginAttempts(ctx context.Context, email string) error
}

type Mailer interface {
	Send(ctx context.Context, m mail.Message) error
}

// ResetService SENDS RESET LINKS AND SETS THE NEW PASSWORD
type ResetService struct {
	store  ResetStore
	mailer Mailer
	cmsURL string
	now    func() time.Time
}

// NewResetService TAKES A nil mailer WHEN EMAIL IS NOT SET UP
func NewResetService(store ResetStore, mailer Mailer, cmsURL string, now func() time.Time) ResetService {
	return ResetService{store: store, mailer: mailer, cmsURL: cmsURL, now: now}
}

// Request EMAILS A RESET LINK. IT ANSWERS THE SAME FOR AN UNKNOWN EMAIL, SO IT NEVER TELLS WHICH EMAILS EXIST
func (s ResetService) Request(ctx context.Context, email string) error {
	if s.mailer == nil {
		return ErrMailDisabled
	}

	// FIND THE ADMIN
	admin, err := s.store.GetAdminByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("get admin: %w", err)
	}

	// SAVE ONLY THE HASH OF A NEW TOKEN, NO ROW CHANGES WHILE THE LAST LINK IS TOO FRESH
	token, err := newResetToken()
	if err != nil {
		return err
	}
	now := s.now()
	saved, err := s.store.SavePasswordResetToken(ctx, db.SavePasswordResetTokenParams{
		AdminID:        admin.ID,
		TokenHash:      hashResetToken(token),
		ExpiresAt:      now.Add(ResetTokenTTL),
		CreatedAt:      now,
		CooldownBefore: now.Add(-ResetCooldown),
	})
	if err != nil {
		return fmt.Errorf("save reset token: %w", err)
	}
	if saved == 0 {
		return nil
	}

	// A FAILED SEND IS ONLY LOGGED, AN ERROR ANSWER WOULD TELL THAT THE EMAIL EXISTS
	if err := s.mailer.Send(ctx, s.message(admin.Email, token)); err != nil {
		slog.Error("send password reset email", "err", err)
	}
	return nil
}

// Reset SETS THE NEW PASSWORD WHEN THE TOKEN IS ALIVE, ONE TOKEN WORKS ONCE
func (s ResetService) Reset(ctx context.Context, token, password string) error {
	// HASH FIRST SO A REFUSED PASSWORD DOES NOT USE UP THE TOKEN
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	// USE UP THE TOKEN AND CHANGE THE PASSWORD IN ONE STATEMENT
	email, err := s.store.ResetAdminPassword(ctx, db.ResetAdminPasswordParams{
		TokenHash:    hashResetToken(token),
		PasswordHash: hash,
		ChangedAt:    s.now(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrResetLinkInvalid
	}
	if err != nil {
		return fmt.Errorf("reset password: %w", err)
	}

	// UNLOCK THE LOGIN, THE PASSWORD IS ALREADY CHANGED SO A FAILURE HERE IS ONLY LOGGED
	if err := s.store.DeleteLoginAttempts(ctx, email); err != nil {
		slog.Error("delete login attempts after reset", "err", err)
	}
	return nil
}

func (s ResetService) message(to, token string) mail.Message {
	link := strings.TrimRight(s.cmsURL, "/") + "/reset-password?token=" + token
	return mail.Message{
		To:      to,
		Subject: constant.MailResetSubject,
		Text:    fmt.Sprintf(constant.MailResetTextFmt, int(ResetTokenTTL/time.Minute), link),
	}
}

func newResetToken() (string, error) {
	// 32 RANDOM BYTES CANNOT BE GUESSED
	raw := make([]byte, resetTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("new reset token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// hashResetToken KEEPS THE RAW TOKEN OUT OF THE DATABASE
func hashResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
