package domain

import "context"

type requestIDKey struct{}

// WithRequestID carries a transport-validated correlation ID across layers.
// It must never be used as an authentication or authorization credential.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID returns the correlation ID, or empty for work without an HTTP request.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
