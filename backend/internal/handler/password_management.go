package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

type passwordChanger interface {
	Change(context.Context, string, string, string, string, time.Time) error
}

type passwordResetter interface {
	Request(context.Context, string, time.Time) error
	Validate(context.Context, string, time.Time) error
	Status(context.Context, string, string, time.Time) (domain.PasswordResetStatus, error)
	Complete(context.Context, string, string, string, time.Time) error
}

const passwordManagementRequestLimit = 65536

func decodePasswordManagementJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	if r == nil || r.Body == nil {
		return ErrInvalidJSONRequest
	}
	r.Body = http.MaxBytesReader(w, r.Body, passwordManagementRequestLimit)
	return DecodeJSON(r, destination)
}

// PasswordManagement exposes password-change and email-reset operations.
type PasswordManagement struct {
	Changer  passwordChanger
	Resetter passwordResetter
}

func (h *PasswordManagement) ValidateDependencies() error {
	if h == nil || h.Changer == nil || h.Resetter == nil {
		return errors.New("password management handlers require all dependencies")
	}
	return nil
}

func (h *PasswordManagement) RequestReset(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if decodePasswordManagementJSON(w, r, &body) != nil {
		requestError(w)
		return
	}
	if body.Email == "" {
		validationError(w)
		return
	}
	if err := h.Resetter.Request(r.Context(), body.Email, time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}

func (h *PasswordManagement) ValidateResetToken(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "PasswordReset")
	if !ok {
		h.writeFailure(w, r, domain.ErrPasswordResetTokenInvalid)
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	if decodePasswordManagementJSON(w, r, &body) != nil {
		requestError(w)
		return
	}
	if body.Token == "" || body.Token != token {
		validationError(w)
		return
	}
	if err := h.Resetter.Validate(r.Context(), token, time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, map[string]bool{"valid": true}, nil)
}

func (h *PasswordManagement) CompleteReset(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "PasswordReset")
	if !ok {
		h.writeFailure(w, r, domain.ErrPasswordResetTokenInvalid)
		return
	}
	var body struct {
		Token        string `json:"token"`
		Password     string `json:"newPassword"`
		Confirmation string `json:"confirmPassword"`
	}
	if decodePasswordManagementJSON(w, r, &body) != nil {
		requestError(w)
		return
	}
	if body.Token == "" || body.Token != token || body.Password == "" || body.Confirmation == "" {
		validationError(w)
		return
	}
	if err := h.Resetter.Complete(r.Context(), token, body.Password, body.Confirmation, time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}

func (h *PasswordManagement) ResetStatus(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "PasswordReset")
	if !ok || strings.TrimSpace(r.PathValue("resetRequestId")) == "" {
		h.writeFailure(w, r, domain.ErrPasswordResetTokenInvalid)
		return
	}
	status, err := h.Resetter.Status(r.Context(), r.PathValue("resetRequestId"), token, time.Now())
	if err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, status, nil)
}

func (h *PasswordManagement) Change(w http.ResponseWriter, r *http.Request) {
	token, ok := authToken(r, "Bearer")
	if !ok {
		h.writeFailure(w, r, domain.ErrSessionInvalid)
		return
	}
	var body struct {
		Current      string `json:"currentPassword"`
		Password     string `json:"newPassword"`
		Confirmation string `json:"confirmPassword"`
	}
	if decodePasswordManagementJSON(w, r, &body) != nil {
		requestError(w)
		return
	}
	if body.Current == "" || body.Password == "" || body.Confirmation == "" {
		validationError(w)
		return
	}
	if err := h.Changer.Change(r.Context(), token, body.Current, body.Password, body.Confirmation, time.Now()); err != nil {
		h.writeFailure(w, r, err)
		return
	}
	_ = WriteSuccess(w, http.StatusOK, nil, nil)
}

func (h *PasswordManagement) writeFailure(w http.ResponseWriter, _ *http.Request, err error) {
	status, value := MapPasswordManagementError(err)
	_ = WriteFailure(w, err, status, value)
}
