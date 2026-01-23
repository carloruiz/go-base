package server

import (
	"context"
	"encoding/json"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/carloruiz/compliance/internal/api"
	"github.com/carloruiz/compliance/internal/gen"
	"github.com/carloruiz/compliance/internal/logging"
	"github.com/cockroachdb/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// responseWriter wraps http.ResponseWriter to capture the status code.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader captures the status code and calls the underlying WriteHeader.
func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Unwrap returns the underlying ResponseWriter for http.ResponseController compatibility.
func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

// LoggingMiddleware returns an HTTP middleware that logs request details.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		logging.Infof(r.Context(),
			"handling request method=%s path=%s remote_addr=%s",
			r.Method,
			r.URL.Path,
			r.RemoteAddr,
		)

		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK, // default if WriteHeader is never called
		}

		next.ServeHTTP(rw, r)

		duration := time.Since(start)

		logging.Infof(r.Context(),
			"handled request method=%s path=%s status=%d duration=%s remote_addr=%s",
			r.Method,
			r.URL.Path,
			rw.statusCode,
			duration,
			r.RemoteAddr,
		)
	})
}

// OtelMiddleware returns an HTTP middleware that records otel metrics.
func OtelMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(rw, r)

		duration := time.Since(start)

		attrs := []attribute.KeyValue{
			attribute.String("http.method", r.Method),
			attribute.String("http.route", r.URL.Path),
			attribute.Int("http.status_code", rw.statusCode),
		}

		requestCounter.Add(r.Context(), 1, metric.WithAttributes(attrs...))
		requestDuration.Record(r.Context(), float64(duration.Milliseconds()), metric.WithAttributes(attrs...))
	})
}

// RecoveryMiddleware returns an HTTP middleware that recovers from panics,
// logs the error with stack trace, and returns a 500 Internal Server Error.
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()
				logging.Errorf(r.Context(),
					"panic recovered: %v\n%s",
					err,
					stack,
				)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// SecurityHandler implements gen.SecurityHandler.
type SecurityHandler struct {
	jwtSecret []byte
}

// NewSecurityHandler creates a new security handler.
func NewSecurityHandler(jwtSecret []byte) *SecurityHandler {
	return &SecurityHandler{
		jwtSecret: jwtSecret,
	}
}

// HandleBearerAuth handles bearer token authentication.
// It validates the JWT and stores the decoded user in context.
// This interface is expected by ogen.
func (s *SecurityHandler) HandleBearerAuth(ctx context.Context, operationName gen.OperationName, t gen.BearerAuth) (context.Context, error) {
	user, err := s.parseAndValidateToken(t.Token)
	if err != nil {
		return nil, err
	}

	return api.NewUserContext(ctx, user), nil
}

// parseAndValidateToken parses and validates the JWT token.
func (s *SecurityHandler) parseAndValidateToken(tokenString string) (*api.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, api.ErrInvalidToken
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return nil, api.ErrInvalidToken
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, api.ErrInvalidToken
	}

	user := &api.User{}

	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return nil, errors.Wrap(api.ErrInvalidToken, "missing sub claim")
	}
	userID, err := uuid.Parse(sub)
	if err != nil {
		return nil, errors.Wrap(api.ErrInvalidToken, "sub is not a valid UUID")
	}
	user.UserID = userID

	orgIDStr, ok := claims["organization_id"].(string)
	if !ok || orgIDStr == "" {
		return nil, errors.Wrap(api.ErrInvalidToken, "missing organization_id claim")
	}
	orgID, err := uuid.Parse(orgIDStr)
	if err != nil {
		return nil, errors.Wrap(api.ErrInvalidToken, "organization_id is not a valid UUID")
	}
	user.OrganizationID = orgID

	if email, ok := claims["email"].(string); ok {
		user.Email = email
	}

	if name, ok := claims["name"].(string); ok {
		user.Name = name
	}

	if roles, ok := claims["roles"].([]any); ok {
		for _, r := range roles {
			if role, ok := r.(string); ok {
				user.Roles = append(user.Roles, role)
			}
		}
	}

	if iat, ok := claims["iat"].(float64); ok {
		user.IssuedAt = int64(iat)
	}

	if exp, ok := claims["exp"].(float64); ok {
		user.ExpiresAt = int64(exp)
	}

	if user.ExpiresAt > 0 && user.ExpiresAt < time.Now().Unix() {
		return nil, errors.Wrap(api.ErrInvalidToken, "token expired")
	}

	return user, nil
}

// ErrorHandler handles errors returned from handlers by logging them and
// returning a JSON error response. This allows handlers to simply return
// errors instead of manually constructing ErrorResponse structs.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	logging.Errorf(ctx, "error while handling %s %s: %+v", r.Method, r.URL.Path, err)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)

	resp := struct {
		Message string `json:"message"`
	}{
		Message: "an internal error occurred",
	}

	_ = json.NewEncoder(w).Encode(resp)
}
