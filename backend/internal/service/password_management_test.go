package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"log/slog"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/security"
)

type passwordResetRepositoryFake struct {
	delivery     *domain.PasswordResetDelivery
	issueErr     error
	issuedHash   [sha256.Size]byte
	recorded     *bool
	validated    bool
	completed    bool
	status       domain.PasswordResetStatus
	statusCalled bool
	recordErr    error
}

func (f *passwordResetRepositoryFake) IssuePasswordReset(_ context.Context, _ string, id string, digest [sha256.Size]byte, _ time.Time) (*domain.PasswordResetDelivery, error) {
	f.issuedHash = digest
	if f.issueErr != nil {
		return nil, f.issueErr
	}
	if f.delivery == nil {
		return nil, nil
	}
	copy := *f.delivery
	copy.RequestID = id
	return &copy, nil
}

func (f *passwordResetRepositoryFake) RecordPasswordResetDelivery(_ context.Context, _ string, delivered bool) error {
	f.recorded = &delivered
	return f.recordErr
}

func (f *passwordResetRepositoryFake) ValidatePasswordReset(context.Context, [sha256.Size]byte, time.Time) error {
	f.validated = true
	return nil
}

func (f *passwordResetRepositoryFake) PasswordResetStatus(context.Context, string, [sha256.Size]byte, time.Time) (domain.PasswordResetStatus, error) {
	f.statusCalled = true
	return f.status, nil
}

func (f *passwordResetRepositoryFake) CompletePasswordReset(context.Context, [sha256.Size]byte, []byte, time.Time, func([]byte) (string, uint16, error)) error {
	f.completed = true
	return nil
}

type passwordResetSenderFake struct {
	link string
	err  error
}

func (f *passwordResetSenderFake) SendPasswordReset(_ context.Context, _, link, _ string) error {
	f.link = link
	return f.err
}

type passwordChangeRepositoryFake struct {
	changeErr error
	changed   bool
	emailFail bool
	recordErr error
}

func (f *passwordChangeRepositoryFake) ChangePassword(_ context.Context, _ [sha256.Size]byte, _, _ []byte, _ time.Time, _ func([]byte, string, uint16) (bool, error), _ func([]byte) (string, uint16, error)) (string, error) {
	if f.changeErr != nil {
		return "", f.changeErr
	}
	f.changed = true
	return "member@example.invalid", nil
}

func (f *passwordChangeRepositoryFake) RecordPasswordChangeEmailFailure(context.Context, [sha256.Size]byte) error {
	f.emailFail = true
	return f.recordErr
}

type passwordHasherFake struct{}

func (passwordHasherFake) Hash(value []byte) (string, uint16, error) { return string(value), 1, nil }
func (passwordHasherFake) Verify(value []byte, encoded string, _ uint16) (bool, error) {
	return string(value) == encoded, nil
}

type passwordChangeSenderFake struct{ err error }

func (f passwordChangeSenderFake) SendPasswordChanged(context.Context, string, string) error {
	return f.err
}

func TestValidatePersonalPassword(t *testing.T) {
	tests := []struct {
		name, password, confirmation string
		wantErr                      error
	}{
		{name: "letters", password: "password", confirmation: "password"},
		{name: "digits", password: "12345678", confirmation: "12345678"},
		{name: "short", password: "abc1234", confirmation: "abc1234", wantErr: ErrPasswordPolicy},
		{name: "space", password: "pass word", confirmation: "pass word", wantErr: ErrPasswordPolicy},
		{name: "special", password: "pass-word", confirmation: "pass-word", wantErr: ErrPasswordPolicy},
		{name: "mismatch", password: "password", confirmation: "password1", wantErr: ErrPasswordConfirmation},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidatePersonalPassword(test.password, test.confirmation); !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidatePersonalPassword() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestPasswordResetRequestUsesFragmentAndKeepsGenericProviderFailure(t *testing.T) {
	repository := &passwordResetRepositoryFake{delivery: &domain.PasswordResetDelivery{Email: "member@example.invalid"}}
	sender := &passwordResetSenderFake{err: errors.New("provider unavailable")}
	service, err := NewPasswordResetService(repository, passwordHasherFake{}, sender, "https://app.example.invalid/reset", passwordAuditLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err = service.Request(context.Background(), "member@example.invalid", time.Now()); err != nil {
		t.Fatalf("Request() returned provider failure: %v", err)
	}
	if repository.recorded == nil || *repository.recorded {
		t.Fatal("provider failure was not recorded as unsuccessful delivery")
	}
	parsed, err := url.Parse(sender.link)
	if err != nil {
		t.Fatalf("parse email link: %v", err)
	}
	if parsed.RawQuery != "" || parsed.Fragment == "" {
		t.Fatalf("reset token link must use only a fragment; got %q", sender.link)
	}
	fragment, err := url.ParseQuery(parsed.Fragment)
	if err != nil || fragment.Get("token") == "" || fragment.Get("resetRequestId") == "" {
		t.Fatalf("reset link fragment is incomplete: %q", parsed.Fragment)
	}
	if repository.issuedHash != sha256.Sum256([]byte(fragment.Get("token"))) {
		t.Fatal("repository received a value other than the one-way token digest")
	}
}

func TestPasswordResetUnknownEmailHasNoDeliveryAndReturnsGenericSuccess(t *testing.T) {
	repository := &passwordResetRepositoryFake{}
	sender := &passwordResetSenderFake{}
	service, err := NewPasswordResetService(repository, passwordHasherFake{}, sender, "https://app.example.invalid/reset", passwordAuditLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err = service.Request(context.Background(), "unknown@example.invalid", time.Now()); err != nil {
		t.Fatalf("Request() error = %v", err)
	}
	if sender.link != "" || repository.recorded != nil {
		t.Fatal("unknown email unexpectedly received reset delivery")
	}
}

func TestPasswordResetValidateAndStatusUseOpaqueToken(t *testing.T) {
	repository := &passwordResetRepositoryFake{status: domain.PasswordResetStatus{Status: "pending"}}
	service, err := NewPasswordResetService(repository, passwordHasherFake{}, &passwordResetSenderFake{}, "https://app.example.invalid/reset", passwordAuditLogger())
	if err != nil {
		t.Fatal(err)
	}
	token, err := security.NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if err = service.Validate(context.Background(), token, time.Now()); err != nil || !repository.validated {
		t.Fatalf("Validate() error=%v called=%t", err, repository.validated)
	}
	status, err := service.Status(context.Background(), "synthetic-request", token, time.Now())
	if err != nil || !repository.statusCalled || status.Status != "pending" {
		t.Fatalf("Status() status=%q error=%v called=%t", status.Status, err, repository.statusCalled)
	}
	if err = service.Validate(context.Background(), "invalid", time.Now()); !errors.Is(err, domain.ErrPasswordResetTokenInvalid) {
		t.Fatalf("Validate(invalid token) error=%v", err)
	}
}

func TestPasswordResetRequestPropagatesQuotaFailure(t *testing.T) {
	repository := &passwordResetRepositoryFake{issueErr: domain.ErrPasswordResetRateLimited}
	service, err := NewPasswordResetService(repository, passwordHasherFake{}, &passwordResetSenderFake{}, "https://app.example.invalid/reset", passwordAuditLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err = service.Request(context.Background(), "member@example.invalid", time.Now()); !errors.Is(err, domain.ErrPasswordResetRateLimited) {
		t.Fatalf("Request() error=%v", err)
	}
}

func TestPasswordResetRequestWithoutConfiguredLinkRecordsFailedDelivery(t *testing.T) {
	repository := &passwordResetRepositoryFake{delivery: &domain.PasswordResetDelivery{Email: "member@example.invalid"}}
	sender := &passwordResetSenderFake{}
	service, err := NewPasswordResetService(repository, passwordHasherFake{}, sender, "", passwordAuditLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err = service.Request(context.Background(), "member@example.invalid", time.Now()); err != nil {
		t.Fatalf("Request() error=%v", err)
	}
	if sender.link != "" || repository.recorded == nil || *repository.recorded {
		t.Fatal("missing link configuration did not become a generic failed delivery")
	}
}

func TestPasswordChangeEmailFailureDoesNotUndoCommittedChange(t *testing.T) {
	repository := &passwordChangeRepositoryFake{}
	service, err := NewPasswordChangeService(repository, passwordHasherFake{}, passwordChangeSenderFake{err: errors.New("provider unavailable")}, passwordAuditLogger())
	if err != nil {
		t.Fatal(err)
	}
	err = service.Change(context.Background(), "synthetic-access-token", "current123", "newpass123", "newpass123", time.Now())
	if err != nil {
		t.Fatalf("Change() returned notification failure: %v", err)
	}
	if !repository.changed || !repository.emailFail {
		t.Fatal("committed password change or notification-failure audit was not recorded")
	}
}

func TestPasswordChangeRejectsUnchangedAndInvalidCurrentPassword(t *testing.T) {
	repository := &passwordChangeRepositoryFake{changeErr: domain.ErrPasswordCurrentInvalid}
	service, err := NewPasswordChangeService(repository, passwordHasherFake{}, passwordChangeSenderFake{}, passwordAuditLogger())
	if err != nil {
		t.Fatal(err)
	}
	if err = service.Change(context.Background(), "synthetic-access-token", "current123", "newpass123", "newpass123", time.Now()); !errors.Is(err, domain.ErrPasswordCurrentInvalid) {
		t.Fatalf("Change() error=%v", err)
	}
	if repository.changed {
		t.Fatal("repository error was not propagated")
	}
	if err = service.Change(context.Background(), "synthetic-access-token", "current123", "short", "short", time.Now()); !errors.Is(err, ErrPasswordPolicy) {
		t.Fatalf("Change(invalid password) error=%v", err)
	}
}

func TestPasswordResetCompleteAllowsSamePasswordAsPrevious(t *testing.T) {
	repository := &passwordResetRepositoryFake{}
	service, err := NewPasswordResetService(repository, passwordHasherFake{}, &passwordResetSenderFake{}, "https://app.example.invalid/reset", passwordAuditLogger())
	if err != nil {
		t.Fatal(err)
	}
	token, err := security.NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if err = service.Complete(context.Background(), token, "samepassword", "samepassword", time.Now()); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if !repository.completed {
		t.Fatal("reset repository was not called")
	}
}

func passwordAuditLogger() *slog.Logger { return slog.New(slog.NewJSONHandler(io.Discard, nil)) }

func TestPasswordServicesRequireAuditFailureLogger(t *testing.T) {
	if _, err := NewPasswordChangeService(&passwordChangeRepositoryFake{}, passwordHasherFake{}, passwordChangeSenderFake{}, nil); err == nil {
		t.Fatal("password change accepted missing audit failure logger")
	}
	if _, err := NewPasswordResetService(&passwordResetRepositoryFake{}, passwordHasherFake{}, &passwordResetSenderFake{}, "", nil); err == nil {
		t.Fatal("password reset accepted missing audit failure logger")
	}
}

func TestResetRecoveryAndCompletionRejectInvalidInputsWithoutRepositoryCalls(t *testing.T) {
	repo := &passwordResetRepositoryFake{}
	s, _ := NewPasswordResetService(repo, passwordHasherFake{}, &passwordResetSenderFake{}, "", passwordAuditLogger())
	now := time.Now().UTC()
	if _, err := s.Status(context.Background(), "reset", "invalid", now); !errors.Is(err, domain.ErrPasswordResetTokenInvalid) || repo.statusCalled {
		t.Fatal("invalid recovery token reached repository")
	}
	if err := s.Complete(context.Background(), "invalid", "Password123", "Password123", now); !errors.Is(err, domain.ErrPasswordResetTokenInvalid) || repo.completed {
		t.Fatal("invalid completion token reached repository")
	}
	token, err := security.NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Complete(context.Background(), token, "short", "short", now); !errors.Is(err, ErrPasswordPolicy) || repo.completed {
		t.Fatal("invalid replacement password reached repository")
	}
}

func TestPostCommitAuditFailureDoesNotMisreportPasswordResult(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil)).With("log_type", "operational")
	repo := &passwordChangeRepositoryFake{recordErr: errors.New("private-audit-credential")}
	s, err := NewPasswordChangeService(repo, passwordHasherFake{}, passwordChangeSenderFake{err: errors.New("private-provider-detail")}, logger)
	if err != nil {
		t.Fatal(err)
	}
	ctx := domain.WithRequestID(context.Background(), "721b5492-98d1-4d85-bd96-8c7e813c9082")
	err = s.Change(ctx, "private-access-token", "Current123", "Changed456", "Changed456", time.Now())
	if err != nil || !repo.changed || !repo.emailFail {
		t.Fatal("committed password change became retryable failure")
	}
	log := output.String()
	if strings.Count(log, "authentication audit persistence failed") != 1 || !strings.Contains(log, `"level":"ERROR"`) || !strings.Contains(log, "721b5492-98d1-4d85-bd96-8c7e813c9082") || strings.Contains(log, "private-") || strings.Contains(log, "Changed456") || strings.Contains(log, "Current123") {
		t.Fatal("post-commit audit failure was lost, duplicated, or exposed secrets")
	}
}

func TestResetDeliveryAuditFailurePreservesAntiEnumeration(t *testing.T) {
	for _, registered := range []bool{false, true} {
		var output bytes.Buffer
		repo := &passwordResetRepositoryFake{recordErr: errors.New("private-audit-detail")}
		if registered {
			repo.delivery = &domain.PasswordResetDelivery{Email: "synthetic@example.test"}
		}
		logger := slog.New(slog.NewJSONHandler(&output, nil)).With("log_type", "operational")
		s, err := NewPasswordResetService(repo, passwordHasherFake{}, &passwordResetSenderFake{}, "https://app.example.invalid/reset", logger)
		if err != nil {
			t.Fatal(err)
		}
		err = s.Request(context.Background(), "synthetic@example.test", time.Now())
		if err != nil {
			t.Fatal("generic reset result changed when delivery audit failed")
		}
		if registered {
			if repo.recorded == nil || !*repo.recorded || strings.Count(output.String(), "audit_write_failed") != 1 || strings.Contains(output.String(), "synthetic@example.test") || strings.Contains(output.String(), "private-") {
				t.Fatal("delivery audit failure missing or sensitive")
			}
		} else if repo.recorded != nil || output.Len() != 0 {
			t.Fatal("unknown account invented a delivery audit")
		}
	}
}
