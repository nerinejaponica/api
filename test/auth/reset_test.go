package auth_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/mock/gomock"

	"github.com/nerinejaponica/api/internal/auth"
	"github.com/nerinejaponica/api/internal/db"
	"github.com/nerinejaponica/api/internal/mail"
	"github.com/nerinejaponica/api/test/mock"
)

type fakeMailer struct {
	sent []mail.Message
	err  error
}

func (f *fakeMailer) Send(_ context.Context, m mail.Message) error {
	f.sent = append(f.sent, m)
	return f.err
}

func newResetService(t *testing.T, mailer auth.Mailer) (auth.ResetService, *mock.MockQuerier) {
	t.Helper()
	querier := mock.NewMockQuerier(gomock.NewController(t))
	return auth.NewResetService(querier, mailer, "https://cms.example.com/admin/", func() time.Time { return fixedNow }), querier
}

func expectAdmin(querier *mock.MockQuerier) {
	querier.EXPECT().GetAdminByEmail(gomock.Any(), "admin@example.com").Return(loginAdmin(), nil)
}

func TestResetRequest_EmailsLinkAndStoresOnlyTheHash(t *testing.T) {
	mailer := &fakeMailer{}
	service, querier := newResetService(t, mailer)
	var saved db.SavePasswordResetTokenParams
	expectAdmin(querier)
	querier.EXPECT().SavePasswordResetToken(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, arg db.SavePasswordResetTokenParams) (int64, error) {
			saved = arg
			return 1, nil
		})

	err := service.Request(context.Background(), "admin@example.com")

	if err != nil || len(mailer.sent) != 1 || mailer.sent[0].To != "admin@example.com" {
		t.Fatalf("err = %v, sent = %+v, want one email to the admin", err, mailer.sent)
	}
	_, after, found := strings.Cut(mailer.sent[0].Text, "https://cms.example.com/admin/reset-password?token=")
	token, _, _ := strings.Cut(after, "\n")
	if !found || len(token) != 43 || saved.TokenHash == token || len(saved.TokenHash) != 64 {
		t.Errorf("token = %q, hash = %q, want a link with the raw token and only its hash saved", token, saved.TokenHash)
	}
	if saved.AdminID != 7 || !saved.ExpiresAt.Equal(fixedNow.Add(auth.ResetTokenTTL)) || !saved.CooldownBefore.Equal(fixedNow.Add(-auth.ResetCooldown)) {
		t.Errorf("saved = %+v, want admin 7 with the ttl and cooldown", saved)
	}
}

func TestResetRequest_CooldownSendsNothing(t *testing.T) {
	mailer := &fakeMailer{}
	service, querier := newResetService(t, mailer)
	expectAdmin(querier)
	querier.EXPECT().SavePasswordResetToken(gomock.Any(), gomock.Any()).Return(int64(0), nil)

	err := service.Request(context.Background(), "admin@example.com")

	if err != nil || len(mailer.sent) != 0 {
		t.Errorf("err = %v, sent = %d, want no email and no error", err, len(mailer.sent))
	}
}

func TestResetRequest_FailedSendIsNotAnError(t *testing.T) {
	service, querier := newResetService(t, &fakeMailer{err: errors.New("mail down")})
	expectAdmin(querier)
	querier.EXPECT().SavePasswordResetToken(gomock.Any(), gomock.Any()).Return(int64(1), nil)

	if err := service.Request(context.Background(), "admin@example.com"); err != nil {
		t.Errorf("err = %v, want nil so the answer does not reveal the email", err)
	}
}

func TestResetRequest_DatabaseErrorOnLookup(t *testing.T) {
	service, querier := newResetService(t, &fakeMailer{})
	querier.EXPECT().GetAdminByEmail(gomock.Any(), gomock.Any()).Return(db.AdminUser{}, errors.New("db down"))

	if err := service.Request(context.Background(), "admin@example.com"); err == nil {
		t.Error("err = nil, want the database error")
	}
}

func TestResetRequest_DatabaseErrorOnSave(t *testing.T) {
	service, querier := newResetService(t, &fakeMailer{})
	expectAdmin(querier)
	querier.EXPECT().SavePasswordResetToken(gomock.Any(), gomock.Any()).Return(int64(0), errors.New("db down"))

	if err := service.Request(context.Background(), "admin@example.com"); err == nil {
		t.Error("err = nil, want the database error")
	}
}

func TestResetRequest_WithoutMailerIsDisabled(t *testing.T) {
	service, _ := newResetService(t, nil)

	if err := service.Request(context.Background(), "admin@example.com"); !errors.Is(err, auth.ErrMailDisabled) {
		t.Errorf("err = %v, want ErrMailDisabled", err)
	}
}

func TestReset_StoresHashOfTheNewPassword(t *testing.T) {
	service, querier := newResetService(t, &fakeMailer{})
	var got db.ResetAdminPasswordParams
	querier.EXPECT().ResetAdminPassword(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, arg db.ResetAdminPasswordParams) (string, error) {
			got = arg
			return "admin@example.com", nil
		})
	querier.EXPECT().DeleteLoginAttempts(gomock.Any(), "admin@example.com").Return(nil)

	err := service.Reset(context.Background(), "raw-token", "a brand new password")

	if err != nil || !auth.CheckPassword(got.PasswordHash, "a brand new password") || got.TokenHash == "raw-token" || !got.ChangedAt.Equal(fixedNow) {
		t.Errorf("err = %v, params = %+v, want the hashed password and token", err, got)
	}
}

func TestReset_ShortPasswordKeepsTheToken(t *testing.T) {
	service, _ := newResetService(t, &fakeMailer{})

	if err := service.Reset(context.Background(), "raw-token", "short"); !errors.Is(err, auth.ErrPasswordTooShort) {
		t.Errorf("err = %v, want ErrPasswordTooShort", err)
	}
}

func TestReset_DeadTokenIsInvalidLink(t *testing.T) {
	service, querier := newResetService(t, &fakeMailer{})
	querier.EXPECT().ResetAdminPassword(gomock.Any(), gomock.Any()).Return("", pgx.ErrNoRows)

	if err := service.Reset(context.Background(), "raw-token", "a brand new password"); !errors.Is(err, auth.ErrResetLinkInvalid) {
		t.Errorf("err = %v, want ErrResetLinkInvalid", err)
	}
}

func TestReset_DatabaseError(t *testing.T) {
	service, querier := newResetService(t, &fakeMailer{})
	querier.EXPECT().ResetAdminPassword(gomock.Any(), gomock.Any()).Return("", errors.New("db down"))

	err := service.Reset(context.Background(), "raw-token", "a brand new password")

	if err == nil || errors.Is(err, auth.ErrResetLinkInvalid) {
		t.Errorf("err = %v, want the database error", err)
	}
}

func TestReset_FailedUnlockStillSucceeds(t *testing.T) {
	service, querier := newResetService(t, &fakeMailer{})
	querier.EXPECT().ResetAdminPassword(gomock.Any(), gomock.Any()).Return("admin@example.com", nil)
	querier.EXPECT().DeleteLoginAttempts(gomock.Any(), gomock.Any()).Return(errors.New("db down"))

	if err := service.Reset(context.Background(), "raw-token", "a brand new password"); err != nil {
		t.Errorf("err = %v, want nil because the password is already changed", err)
	}
}
