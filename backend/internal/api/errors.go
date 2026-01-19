package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/carloruiz/compliance/internal/gen"
	"github.com/carloruiz/compliance/internal/logging"
)

// ErrorHandler handles errors returned from handlers by logging them and
// returning a JSON error response. This allows handlers to simply return
// errors instead of manually constructing ErrorResponse structs.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, r *http.Request, err error) {
	logging.Errorf(ctx, "error while handling %s %s: %+v", r.Method, r.URL.Path, err)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)

	resp := gen.ErrorResponse{
		Error:   "internal_error",
		Message: "an internal error occurred",
	}

	_ = json.NewEncoder(w).Encode(resp)
}
