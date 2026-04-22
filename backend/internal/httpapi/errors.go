// Package httpapi contains the REST handlers and routing for the backend.
// It exposes endpoints under /api/v1 plus a /healthz probe.
//
// Naming: the package is "httpapi" (not "http") to avoid shadowing the
// net/http standard library import in callers.
package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type apiErrorEnvelope struct {
	Error apiError `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Default().Warn("http: encode response failed", "err", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, apiErrorEnvelope{Error: apiError{Code: code, Message: msg}})
}
