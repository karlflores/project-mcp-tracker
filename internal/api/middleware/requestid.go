package middleware

import (
	"net/http"

	"github.com/google/uuid"
)

const headerRequestID = "X-Request-ID"

// RequestID injects an X-Request-ID header into each request/response.
// If the incoming request already has an X-Request-ID it is echoed back;
// otherwise a new UUID is generated.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get(headerRequestID)
		if rid == "" {
			rid = uuid.New().String()
		}
		w.Header().Set(headerRequestID, rid)
		next.ServeHTTP(w, r)
	})
}
