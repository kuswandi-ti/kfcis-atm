package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

func TestRequestIDValidatesAndPropagates(t *testing.T) {
	valid := "721b5492-98d1-4d85-bd96-8c7e813c9082"
	for _, tc := range []struct {
		name, header string
		duplicate    bool
		preserve     bool
	}{
		{"valid", valid, false, true},
		{"uppercase valid", strings.ToUpper(valid), false, true},
		{"missing", "", false, false},
		{"empty", "", true, false},
		{"duplicate", valid, true, false},
		{"invalid", "bad", false, false},
		{"v1", "721b5492-98d1-11d5-bd96-8c7e813c9082", false, false},
		{"noncanonical", "{721b5492-98d1-4d85-bd96-8c7e813c9082}", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var contextID string
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				contextID = domain.RequestID(r.Context())
				w.WriteHeader(http.StatusNoContent)
			})
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.header != "" || tc.duplicate {
				r.Header.Add("X-Request-ID", tc.header)
			}
			if tc.duplicate {
				r.Header.Add("X-Request-ID", tc.header)
			}
			w := httptest.NewRecorder()
			RequestID(next).ServeHTTP(w, r)
			id := w.Header().Get("X-Request-ID")
			parsed, err := uuid.Parse(id)
			if err != nil || parsed.Version() != 4 || parsed.Variant() != uuid.RFC4122 || parsed.String() != id {
				t.Fatalf("response ID is not canonical UUID v4: %q", id)
			}
			if contextID != id {
				t.Fatal("context and response IDs differ")
			}
			if tc.preserve && id != strings.ToLower(tc.header) {
				t.Fatal("valid request ID was not preserved canonically")
			}
			if !tc.preserve && id == strings.ToLower(tc.header) {
				t.Fatal("invalid request ID was accepted")
			}
		})
	}
}

func TestRequestIDMatchesErrorEnvelope(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := WriteError(w, http.StatusBadRequest, APIError{Code: "INVALID_REQUEST", Message: "Invalid"}); err != nil {
			t.Error(err)
		}
	}))
	h.ServeHTTP(w, r)
	var body errorEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.RequestID != w.Header().Get("X-Request-ID") || body.Error.RequestID == "" {
		t.Fatal("error response ID differs from response header")
	}
}
