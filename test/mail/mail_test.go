package mail_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nerinejaponica/api/internal/mail"
)

var message = mail.Message{To: "admin@example.com", Subject: "subject", Text: "text"}

func resendServer(t *testing.T, status int, seen *string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*seen = r.Header.Get("Authorization") + " " + string(body)
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestResend_SendsMessageWithKey(t *testing.T) {
	var seen string
	mailer := mail.NewResend(resendServer(t, http.StatusOK, &seen), "key", "cms@example.com")

	err := mailer.Send(context.Background(), message)

	if err != nil || !strings.HasPrefix(seen, "Bearer key ") || !strings.Contains(seen, `"to":["admin@example.com"]`) || !strings.Contains(seen, `"from":"cms@example.com"`) {
		t.Errorf("err = %v, request = %s, want the key and the message", err, seen)
	}
}

func TestResend_RefusedSendIsAnError(t *testing.T) {
	var seen string
	mailer := mail.NewResend(resendServer(t, http.StatusForbidden, &seen), "key", "cms@example.com")

	if err := mailer.Send(context.Background(), message); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("err = %v, want an error with status 403", err)
	}
}

func TestResend_UnreachableServerIsAnError(t *testing.T) {
	mailer := mail.NewResend("http://127.0.0.1:1", "key", "cms@example.com")

	if err := mailer.Send(context.Background(), message); err == nil {
		t.Error("err = nil, want a connection error")
	}
}

func TestResend_BrokenURLIsAnError(t *testing.T) {
	mailer := mail.NewResend("://broken", "key", "cms@example.com")

	if err := mailer.Send(context.Background(), message); err == nil {
		t.Error("err = nil, want a request error")
	}
}

func TestConsole_NeverFails(t *testing.T) {
	if err := (mail.Console{}).Send(context.Background(), message); err != nil {
		t.Errorf("err = %v, want nil", err)
	}
}
