package handler

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/kuswandi-ti/kfcis-atm/backend/internal/domain"
)

// RequestID ensures one canonical UUID v4 identifies the complete HTTP request.
// Client-provided IDs are correlation hints only and never authorize access.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.Header.Values("X-Request-ID")
		id := ""
		if len(values) == 1 && canonicalUUIDv4(values[0]) {
			id = strings.ToLower(values[0])
		} else {
			id = uuid.NewString()
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(domain.WithRequestID(r.Context(), id)))
	})
}

func canonicalUUIDv4(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	id, err := uuid.Parse(value)
	return err == nil && id.Version() == 4 && id.Variant() == uuid.RFC4122 && id.String() == strings.ToLower(value)
}
